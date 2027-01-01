package pvf

import (
	"bytes"
	"compress/zlib"
	"container/list"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"math/bits"
	"os"
	"runtime"
	"strings"
	"sync"
	"unicode/utf16"
	"unicode/utf8"
)

// The NKPI container of current clients:
//
//	header | file table | path hash | string pools | group table | body
//
// Files live in zlib-compressed groups. Scripts refer to strings by their offset in one of two pools.
// Every section except the file table is XORed with a keystream that depends on the section.
//
// Archive presents it in the terms of the legacy format, which the rest of PvfForge works with:
// scripts get the legacy header and token types, their strings become indexes into the StringTable,
// and UTF-16 text becomes UTF-8.
const (
	nkpiHeaderLen = 48
	nkpiFileLen   = 24
	nkpiGroupLen  = 8
	nkpiNamesLead = 8

	// Offsets of the known header fields: numbers of files and groups, lengths of the sections.
	nkpiFieldFiles  = 24
	nkpiFieldBody   = 32
	nkpiFieldGroups = 36
	nkpiFieldHash   = 40
	nkpiFieldNames  = 44

	nkpiScript = 1
	nkpiText   = 3

	// NkpiEmptyString is the sentinel used in NKPI scripts for an empty string reference.
	NkpiEmptyString = math.MaxUint32
	// nkpiBadString marks a non-empty raw string reference that could not be resolved.
	nkpiBadString = math.MaxUint32 - 1

	nkpiDataSalt   = 0x269EC3
	nkpiStringSalt = 0x269EC9

	nkpiCacheBytes = 256 << 20
)

// nkpiKeyset holds the cipher parameters of an NKPI variant.
type nkpiKeyset struct {
	mult, mult4            uint32
	head, hash, grpi, body string
	ascii, wide            nkpiStrings
}

var (
	nkpiNewKeys = nkpiKeyset{
		mult: 0x393, mult4: 0x339E9711,
		head: "hEAd", hash: "hash", grpi: "grpi", body: "bODy",
		ascii: nkpiStrings{"StRa", 0xAA74472E},
		wide:  nkpiStrings{"StRw", 0x9A82F037},
	}
	nkpiOldKeys = nkpiKeyset{
		mult: 0x1C1, mult4: 0x76826701,
		head: "HeaD", hash: "HASH", grpi: "GRPI", body: "BodY",
		ascii: nkpiStrings{"sTrA", 0xAA74472E},
		wide:  nkpiStrings{"sTrW", 0x9A82F037},
	}
)

// crypt encrypts or decrypts buf in place using this keyset.
func (ks nkpiKeyset) crypt(key string, salt uint32, buf []byte) {
	const lcg = 0x343FD
	seed := uint32(key[0])*ks.mult4 + ks.mult*(uint32(key[3])+ks.mult*(uint32(key[2])+ks.mult*uint32(key[1])))
	next := func() uint32 {
		hi := lcg*seed + salt
		seed = lcg*hi + salt
		return hi&0xFFFF0000 | seed>>16
	}
	n := len(buf) &^ 3
	for i := 0; i < n; i += 4 {
		binary.LittleEndian.PutUint32(buf[i:], binary.LittleEndian.Uint32(buf[i:])^next())
	}
	if n < len(buf) {
		var last [4]byte
		binary.LittleEndian.PutUint32(last[:], next())
		for i := n; i < len(buf); i++ {
			buf[i] ^= last[i-n]
		}
	}
}

// nkpiCrypt encrypts or decrypts buf in place with the new NKPI keyset.
func nkpiCrypt(key string, salt uint32, buf []byte) {
	nkpiNewKeys.crypt(key, salt, buf)
}

func nkpiInflate(data []byte, size int) ([]byte, error) {
	// zlib cannot expand data by more than about 1032 times.
	if size < 0 || size/1100 > len(data) {
		return nil, fmt.Errorf("invalid uncompressed size %d", size)
	}
	r, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	out := make([]byte, size)
	if _, err := io.ReadFull(r, out); err != nil {
		return nil, err
	}
	// Reading up to the end also verifies the checksum.
	if n, err := io.Copy(io.Discard, r); err != nil {
		return nil, err
	} else if n > 0 {
		return nil, fmt.Errorf("%d bytes more than the expected %d", n, size)
	}
	return out, nil
}

type nkpiArchive struct {
	keys   nkpiKeyset
	digest [sha256.Size]byte // of everything before the body
	groups []nkpiGroup
	ascii  nkpiPool
	wide   nkpiPool
	refs   []uint32 // references to the strings of the string table
	cache  nkpiCache
}

// nkpiSections holds everything before the body. The strings are still encrypted.
type nkpiSections struct {
	header, table, hash, names, groups []byte
	digest                             [sha256.Size]byte
	bodyAt, bodyLen                    int64
}

type nkpiGroup struct {
	offset       int64
	packed, size int
}

// nkpiFile locates a file inside its group.
type nkpiFile struct {
	group, offset, size uint32
	kind                uint32
}

// nkpiPool maps the position of a string in a pool to its index in the string table.
type nkpiPool struct {
	first  uint32
	starts []uint64
	before []uint32
}

func (p *nkpiPool) index(pos uint32) uint32 {
	word, bit := int(pos/64), uint64(1)<<(pos%64)
	if word >= len(p.starts) || p.starts[word]&bit == 0 {
		return nkpiBadString
	}
	return p.first + p.before[word] + uint32(bits.OnesCount64(p.starts[word]&(bit-1)))
}

func newNkpiPool(first, length int, starts []uint32) nkpiPool {
	p := nkpiPool{first: uint32(first), starts: make([]uint64, length/64+1), before: make([]uint32, length/64+1)}
	for _, s := range starts {
		p.starts[s/64] |= 1 << (s % 64)
	}
	n := 0
	for i, w := range p.starts {
		p.before[i] = uint32(n)
		n += bits.OnesCount64(w)
	}
	return p
}

// stringIndex returns NkpiEmptyString for an empty marker, or nkpiBadString if ref is not the start of a string.
func (k *nkpiArchive) stringIndex(ref uint32) uint32 {
	if ref == NkpiEmptyString {
		return NkpiEmptyString
	}
	if ref&1 != 0 {
		return k.wide.index(ref >> 1)
	}
	return k.ascii.index(ref >> 1)
}

func readNkpiSections(f io.ReaderAt, size int64, keys nkpiKeyset) (*nkpiSections, error) {
	header := make([]byte, nkpiHeaderLen)
	if _, err := f.ReadAt(header, 0); err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	keys.crypt(keys.head, nkpiDataSalt, header)
	field := func(off int) int64 { return int64(binary.LittleEndian.Uint32(header[off:])) }
	files, bodyLen, groups, hashLen, namesLen := field(nkpiFieldFiles), field(nkpiFieldBody), field(nkpiFieldGroups), field(nkpiFieldHash), field(nkpiFieldNames)

	tableLen, groupsLen := files*nkpiFileLen, groups*nkpiGroupLen
	bodyAt := nkpiHeaderLen + tableLen + hashLen + namesLen + groupsLen
	if string(header[:4]) != "nkpi" || bodyAt+bodyLen > size {
		return nil, fmt.Errorf("invalid header: %d files, %d groups, %d bytes of data in a file of %d bytes", files, groups, bodyLen, size)
	}
	buf := make([]byte, bodyAt)
	if _, err := f.ReadAt(buf, 0); err != nil {
		return nil, fmt.Errorf("read file table: %w", err)
	}
	s := &nkpiSections{header: header, digest: sha256.Sum256(buf), bodyAt: bodyAt, bodyLen: bodyLen}
	rest := buf[nkpiHeaderLen:]
	next := func(n int64) []byte {
		part := rest[:n:n]
		rest = rest[n:]
		return part
	}
	s.table, s.hash, s.names, s.groups = next(tableLen), next(hashLen), next(namesLen), next(groupsLen)
	keys.crypt(keys.hash, nkpiDataSalt, s.hash)
	keys.crypt(keys.grpi, nkpiDataSalt, s.groups)
	return s, nil
}

func openNkpi(path string, f *os.File, size int64, keys nkpiKeyset) (*Archive, error) {
	s, err := readNkpiSections(f, size, keys)
	if err != nil {
		return nil, err
	}
	table, groupTable := s.table, s.groups
	files, groups := len(table)/nkpiFileLen, len(groupTable)/nkpiGroupLen

	k := &nkpiArchive{keys: keys, digest: s.digest, groups: make([]nkpiGroup, groups), cache: nkpiCache{entries: map[uint32]*list.Element{}, order: list.New()}}
	start := int64(0)
	for i := range k.groups {
		end := int64(binary.LittleEndian.Uint32(groupTable[i*nkpiGroupLen:]))
		if end < start || end > s.bodyLen {
			return nil, fmt.Errorf("group %d has the invalid range [%d:%d]", i, start, end)
		}
		k.groups[i] = nkpiGroup{
			offset: s.bodyAt + start, packed: int(end - start),
			size: int(binary.LittleEndian.Uint32(groupTable[i*nkpiGroupLen+4:])),
		}
		start = end
	}

	st, err := k.readStrings(s.names)
	if err != nil {
		return nil, fmt.Errorf("read strings: %w", err)
	}

	a := &Archive{
		filePath: path, format: FormatNewNkpi, file: f, nkpi: k,
		dataBaseOffset: s.bodyAt,
		encoding:       EncodingUTF8, stringTable: st, stringView: NewStringView(),
		entries: make(map[string]*Entry, files), entryList: make([]*Entry, files),
	}
	all := make([]Entry, files)
	for i := range all {
		row := table[i*nkpiFileLen:]
		col := func(n int) uint32 { return binary.LittleEndian.Uint32(row[n*4:]) }
		name, ok := st.Get(int(k.stringIndex(col(0))))
		if !ok {
			return nil, fmt.Errorf("file %d has no name", i)
		}
		// Files in the root have no directory string.
		if dir, _ := st.Get(int(k.stringIndex(col(1)))); dir != "" {
			name = dir + "/" + name
		}
		loc := nkpiFile{group: col(2), offset: col(3), size: col(4), kind: col(5)}
		if int64(loc.group) >= int64(groups) || int64(loc.offset)+int64(loc.size) > int64(k.groups[loc.group].size) {
			return nil, fmt.Errorf("file %q lies outside its group", name)
		}
		key := NormalizePath(name)
		for a.entries[key] != nil {
			key += "(diff)"
		}
		all[i] = Entry{Path: key, nkpi: loc}
		a.entries[key] = &all[i]
		a.entryList[i] = &all[i]
	}
	if err := a.measureNkpi(); err != nil {
		return nil, err
	}
	return a, nil
}

// nkpiStrings identifies one of the two string pools.
type nkpiStrings struct {
	key  string
	mask uint32
}

// split cuts the pool off the front of data. raw is the pool as stored, with its header.
func (p nkpiStrings) split(keys nkpiKeyset, data []byte) (raw, plain, rest []byte, err error) {
	if len(data) < 8 {
		return nil, nil, nil, io.ErrUnexpectedEOF
	}
	packed := binary.LittleEndian.Uint32(data) ^ p.mask
	size := binary.LittleEndian.Uint32(data[4:]) ^ packed
	if int64(packed) > int64(len(data)-8) {
		return nil, nil, nil, fmt.Errorf("pool %s: %w", p.key, io.ErrUnexpectedEOF)
	}
	raw, rest = data[:8+int(packed)], data[8+int(packed):]
	buf := bytes.Clone(raw[8:])
	keys.crypt(p.key, nkpiStringSalt, buf)
	if plain, err = nkpiInflate(buf, int(size)); err != nil {
		return nil, nil, nil, fmt.Errorf("pool %s: %w", p.key, err)
	}
	return raw, plain, rest, nil
}

// readStrings puts the strings of both pools into one table, in pool order.
func (k *nkpiArchive) readStrings(section []byte) (*StringTable, error) {
	// The purpose of the first 8 bytes is unknown.
	_, ascii, rest, err := k.keys.ascii.split(k.keys, section[min(nkpiNamesLead, len(section)):])
	if err != nil {
		return nil, err
	}
	_, wide, _, err := k.keys.wide.split(k.keys, rest)
	if err != nil {
		return nil, err
	}

	var texts []StringEntry
	var starts []uint32
	text := string(ascii)
	for pos := 0; pos < len(text); {
		end := strings.IndexByte(text[pos:], 0)
		if end < 0 {
			end = len(text) - pos
		}
		s := text[pos : pos+end]
		if !utf8.ValidString(s) {
			s, _ = DecodeText([]byte(s), EncodingCN)
		}
		texts = append(texts, StringEntry{Index: len(texts), Text: s})
		starts = append(starts, uint32(pos))
		k.refs = append(k.refs, uint32(pos)*2)
		pos += end + 1
	}
	k.ascii = newNkpiPool(0, len(ascii), starts)

	first := len(texts)
	starts = starts[:0]
	units := utf16Units(wide)
	for pos := 0; pos < len(units); {
		end := pos
		for end < len(units) && units[end] != 0 {
			end++
		}
		texts = append(texts, StringEntry{Index: len(texts), Text: string(utf16.Decode(units[pos:end]))})
		starts = append(starts, uint32(pos))
		k.refs = append(k.refs, uint32(pos)*2+1)
		pos = end + 1
	}
	k.wide = newNkpiPool(first, len(units), starts)
	// The entries have no raw bytes: a table of this format is never encoded as stringtable.bin.
	return newBaseStringTable(texts, EncodingUTF8), nil
}

func utf16Units(raw []byte) []uint16 {
	out := make([]uint16, len(raw)/2)
	for i := range out {
		out[i] = binary.LittleEndian.Uint16(raw[i*2:])
	}
	return out
}

// measureNkpi reads every group once. The container stores no checksums of files, and the length of
// a file as presented to callers is not that in the file table.
func (a *Archive) measureNkpi() error {
	k := a.nkpi
	sums := make([]uint32, a.stringTable.Count())
	for i := range sums {
		s, _ := a.stringTable.Get(i)
		sums[i] = crc32.ChecksumIEEE([]byte(s))
	}
	byGroup := make([][]*Entry, len(k.groups))
	for _, e := range a.entryList {
		byGroup[e.nkpi.group] = append(byGroup[e.nkpi.group], e)
	}

	jobs := make(chan int)
	errs := make(chan error, 1)
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Go(func() {
			for g := range jobs {
				data, err := a.inflateNkpi(uint32(g))
				if err != nil {
					select {
					case errs <- err:
					default:
					}
					continue
				}
				for _, e := range byGroup[g] {
					raw := data[e.nkpi.offset : e.nkpi.offset+e.nkpi.size]
					e.DataLen, e.Checksum = k.measure(raw, e.nkpi.kind, sums)
				}
			}
		})
	}
	for g := range k.groups {
		if len(byGroup[g]) > 0 {
			jobs <- g
		}
	}
	close(jobs)
	wg.Wait()
	select {
	case err := <-errs:
		return err
	default:
		return nil
	}
}

// measure returns the length of the presented file and a checksum. The checksum of a script covers the
// text of its strings, so that it does not depend on where the archive keeps them.
func (k *nkpiArchive) measure(raw []byte, kind uint32, sums []uint32) (int, uint32) {
	if len(raw) == 0 {
		return 0, 0
	}
	switch kind {
	case nkpiScript:
		sum := uint32(2166136261)
		for i := 0; i+5 <= len(raw); i += 5 {
			v := binary.LittleEndian.Uint32(raw[i+1:])
			if nkpiIsString(raw[i]) {
				if idx := k.stringIndex(v); idx != NkpiEmptyString && idx != nkpiBadString {
					v = sums[idx]
				}
			}
			sum = (sum ^ uint32(raw[i])) * 16777619
			sum = bits.RotateLeft32((sum^v)*0x9E3779B1, 13)
		}
		return 2 + len(raw)/5*5, sum
	case nkpiText:
		text := k.present(raw, kind)
		return len(text), crc32.ChecksumIEEE(text)
	}
	return len(raw), crc32.ChecksumIEEE(raw)
}

func nkpiIsString(kind byte) bool { return kind == 3 || kind >= 5 && kind <= 7 }

// nkpiTokenType translates a token type to the legacy one. Types without a known counterpart move to a
// range that the legacy format does not use, so that they stay distinguishable.
func nkpiTokenType(kind byte) ScriptType {
	switch {
	case kind <= 3:
		return ScriptType(kind + 2)
	case kind >= 5 && kind <= 7:
		return ScriptType(kind + 1)
	}
	return ScriptType(kind | 0x80)
}

// present converts the content of a file to its legacy form.
func (k *nkpiArchive) present(raw []byte, kind uint32) []byte {
	switch kind {
	case nkpiScript:
		out := make([]byte, 2+len(raw)/5*5)
		out[0], out[1] = 0xB0, 0xD0
		for i := 0; i+5 <= len(raw); i += 5 {
			v := binary.LittleEndian.Uint32(raw[i+1:])
			if nkpiIsString(raw[i]) {
				v = k.stringIndex(v)
			}
			out[i+2] = byte(nkpiTokenType(raw[i]))
			binary.LittleEndian.PutUint32(out[i+3:], v)
		}
		return out
	case nkpiText:
		text := string(utf16.Decode(utf16Units(raw)))
		return []byte(strings.TrimRight(text, "\x00")) // these files end with a NUL
	}
	return bytes.Clone(raw)
}

func (a *Archive) readNkpiEntry(e *Entry) ([]byte, error) {
	if e.nkpi.size == 0 {
		return nil, nil
	}
	data, err := a.nkpi.cache.get(e.nkpi.group, a.nkpi.groups[e.nkpi.group].size, a.inflateNkpi)
	if err != nil {
		return nil, fmt.Errorf("read entry %q: %w", e.Path, err)
	}
	return a.nkpi.present(data[e.nkpi.offset:e.nkpi.offset+e.nkpi.size], e.nkpi.kind), nil
}

func (a *Archive) inflateNkpi(group uint32) ([]byte, error) {
	g := a.nkpi.groups[group]
	buf := make([]byte, g.packed)
	a.mu.RLock()
	f := a.file
	if f == nil {
		a.mu.RUnlock()
		return nil, errArchiveClosed
	}
	_, err := f.ReadAt(buf, g.offset)
	a.mu.RUnlock()
	if err == nil {
		a.nkpi.keys.crypt(a.nkpi.keys.body, nkpiDataSalt, buf)
		buf, err = nkpiInflate(buf, g.size)
	}
	if err != nil {
		return nil, fmt.Errorf("group %d: %w", group, err)
	}
	return buf, nil
}

// nkpiCache keeps recently used groups. Files that are read together usually share one.
type nkpiCache struct {
	mu      sync.Mutex
	entries map[uint32]*list.Element
	order   *list.List
	bytes   int
}

type nkpiCached struct {
	group uint32
	size  int
	once  sync.Once
	data  []byte
	err   error
}

func (c *nkpiCache) get(group uint32, size int, load func(uint32) ([]byte, error)) ([]byte, error) {
	c.mu.Lock()
	el, ok := c.entries[group]
	if ok {
		c.order.MoveToFront(el)
	} else {
		el = c.order.PushFront(&nkpiCached{group: group, size: size})
		c.entries[group] = el
		c.bytes += size
		for c.bytes > nkpiCacheBytes && c.order.Len() > 1 {
			c.drop(c.order.Back())
		}
	}
	item := el.Value.(*nkpiCached)
	c.mu.Unlock()

	item.once.Do(func() { item.data, item.err = load(group) })
	if item.err != nil {
		c.mu.Lock()
		if c.entries[group] == el {
			c.drop(el)
		}
		c.mu.Unlock()
	}
	return item.data, item.err
}

func (c *nkpiCache) drop(el *list.Element) {
	item := c.order.Remove(el).(*nkpiCached)
	delete(c.entries, item.group)
	c.bytes -= item.size
}
