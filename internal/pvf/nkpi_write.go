package pvf

import (
	"bufio"
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"path"
	"slices"
	"strings"
	"unicode/utf16"
)

// Saving an NKPI archive only appends. The stored groups and strings keep their bytes and positions, so
// that every reference that was not edited stays valid, including those in places whose meaning is
// unknown. Edited and new files go to new groups; the space of the replaced versions is not reclaimed.
//
// This is how the official updates extend the archive too.

const (
	// The original archives start a new group once the current one has reached this size.
	nkpiGroupSize = 64 << 10

	nkpiNoDir = math.MaxUint32
	// Offsets are kept in the positive range of int32, in case the client reads them as signed.
	nkpiMaxOffset = math.MaxInt32
)

// ErrNkpiLimit is returned for changes that cannot be saved in an NKPI archive yet.
var ErrNkpiLimit = errors.New("NKPI 格式的 PVF 目前只支持修改脚本和新增脚本")

func nkpiLimit(format string, args ...any) error {
	return fmt.Errorf("%w：%s", ErrNkpiLimit, fmt.Sprintf(format, args...))
}

// CheckOverride reports why the format of the archive cannot store a change.
func (a *Archive) CheckOverride(ov FileOverride) error {
	if a.nkpi == nil {
		return nil
	}
	p := NormalizePath(ov.Path)
	e, exists := a.entries[p]
	switch ext := path.Ext(p); {
	case ov.Deleted && exists:
		return nkpiLimit("不能删除原有文件 %s", p)
	case ov.Deleted:
		return nil
	case exists && e.nkpi.kind != nkpiScript, ext == ".xui", ext == ".lua", ext == ".str":
		return nkpiLimit("%s 是文本文件，暂不能修改或新增", p)
	case len(ov.Data) > 0 && !IsBinaryScript(ov.Data):
		return nkpiLimit("%s 的内容不是脚本", p)
	case !exists && !strings.Contains(p, "/"):
		return nkpiLimit("不能在根目录新增文件 %s", p)
	case !exists && !isPrintableASCII(p):
		return nkpiLimit("新增文件的路径只能使用英文字符：%s", p)
	}
	if len(ov.Data) == 0 {
		return nil
	}
	if (len(ov.Data)-2)%5 != 0 {
		return fmt.Errorf("%s: %d stray byte(s) after the last token", p, (len(ov.Data)-2)%5)
	}
	tokens, err := DecodeTokens(ov.Data)
	if err != nil {
		return fmt.Errorf("%s: %w", p, err)
	}
	for i, t := range tokens {
		if _, ok := nkpiRawType(t.Type); !ok {
			return nkpiLimit("%s 的第 %d 个 token 是 NKPI 没有的类型 %d", p, i+1, t.Type)
		}
	}
	return nil
}

func isPrintableASCII(s string) bool {
	for i := range len(s) {
		if s[i] < 0x20 || s[i] > 0x7E {
			return false
		}
	}
	return true
}

// nkpiRawType is the inverse of nkpiTokenType for the known types.
func nkpiRawType(t ScriptType) (byte, bool) {
	switch {
	case t >= TokenInt && t <= TokenSection:
		return byte(t) - 2, true
	case t >= TokenCommand && t <= TokenCommandSeparator:
		return byte(t) - 1, true
	}
	return 0, false
}

// nkpiGrowingPool collects the strings that are appended to a pool.
type nkpiGrowingPool struct {
	nkpiStrings
	raw   []byte // the pool as stored
	plain []byte
	grown bool
}

func (p *nkpiGrowingPool) append(b []byte) {
	if !p.grown {
		p.plain = slices.Clone(p.plain)
		p.grown = true
	}
	p.plain = append(p.plain, b...)
}

func (p *nkpiGrowingPool) encode(keys nkpiKeyset) ([]byte, error) {
	if !p.grown {
		return p.raw, nil
	}
	packed, err := nkpiDeflate(p.plain, zlib.DefaultCompression)
	if err != nil {
		return nil, err
	}
	keys.crypt(p.key, nkpiStringSalt, packed)
	out := binary.LittleEndian.AppendUint32(nil, uint32(len(packed))^p.mask)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(p.plain))^uint32(len(packed)))
	return append(out, packed...), nil
}

func nkpiDeflate(data []byte, level int) ([]byte, error) {
	var buf bytes.Buffer
	w, err := zlib.NewWriterLevel(&buf, level)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(data); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// nkpiWriter holds the sections of the new archive.
type nkpiWriter struct {
	a           *Archive
	st          *StringTable
	ascii, wide nkpiGrowingPool
	added       map[string]uint32 // references to strings that are not in the archive

	table, groups []byte
	files         int
	group         []byte // the group being filled
	bodyLen       int64  // including the new groups
	body          []byte // the new groups
}

// ref returns the reference to a string of the string table, and adds the string if it is new.
func (w *nkpiWriter) ref(idx uint32) (uint32, error) {
	if idx == NkpiEmptyString {
		return NkpiEmptyString, nil
	}
	if int64(idx) < int64(len(w.a.nkpi.refs)) {
		return w.a.nkpi.refs[idx], nil
	}
	s, ok := w.st.Get(int(idx))
	if !ok {
		return 0, fmt.Errorf("string %d does not exist", idx)
	}
	return w.intern(s)
}

func (w *nkpiWriter) intern(s string) (uint32, error) {
	if i, ok := w.a.stringTable.baseByText[s]; ok {
		return w.a.nkpi.refs[i], nil
	}
	if ref, ok := w.added[s]; ok {
		return ref, nil
	}
	if strings.IndexByte(s, 0) >= 0 {
		return 0, fmt.Errorf("string %q contains a NUL", s)
	}
	var pos int
	var odd uint32
	if strings.ContainsFunc(s, func(r rune) bool { return r > 0x7F }) {
		pos, odd = len(w.wide.plain)/2, 1
		b := make([]byte, 0, len(s)+2)
		for _, u := range utf16.Encode([]rune(s)) {
			b = binary.LittleEndian.AppendUint16(b, u)
		}
		w.wide.append(append(b, 0, 0))
	} else {
		pos = len(w.ascii.plain)
		w.ascii.append(append([]byte(s), 0))
	}
	if pos > nkpiMaxOffset/2 {
		return 0, errors.New("the string pool is full")
	}
	ref := uint32(pos)*2 + odd
	w.added[s] = ref
	return ref, nil
}

func (w *nkpiWriter) encodeScript(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}
	tokens, err := DecodeTokens(data)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(tokens)*5)
	for i, t := range tokens {
		kind, ok := nkpiRawType(t.Type)
		if !ok {
			return nil, fmt.Errorf("token %d has the unknown type %d", i, t.Type)
		}
		v := t.Value
		if nkpiIsString(kind) {
			if v, err = w.ref(v); err != nil {
				return nil, fmt.Errorf("token %d: %w", i, err)
			}
		}
		out = binary.LittleEndian.AppendUint32(append(out, kind), v)
	}
	return out, nil
}

func (w *nkpiWriter) flush() error {
	if len(w.group) == 0 {
		return nil
	}
	packed, err := nkpiDeflate(w.group, zlib.BestCompression)
	if err != nil {
		return err
	}
	w.a.nkpi.keys.crypt(w.a.nkpi.keys.body, nkpiDataSalt, packed)
	w.body = append(w.body, packed...)
	if w.bodyLen += int64(len(packed)); w.bodyLen > nkpiMaxOffset {
		return errors.New("the archive exceeds 2 GB")
	}
	w.groups = binary.LittleEndian.AppendUint32(w.groups, uint32(w.bodyLen))
	w.groups = binary.LittleEndian.AppendUint32(w.groups, uint32(len(w.group)))
	w.group = w.group[:0]
	return nil
}

// store puts the content of a file in the current group and its location in a row of the file table.
func (w *nkpiWriter) store(row, content []byte) error {
	le := binary.LittleEndian
	le.PutUint32(row[16:], uint32(len(content)))
	if len(content) == 0 {
		return nil // an empty file may lie anywhere
	}
	le.PutUint32(row[8:], uint32(len(w.groups)/nkpiGroupLen))
	le.PutUint32(row[12:], uint32(len(w.group)))
	w.group = append(w.group, content...)
	if len(w.group) >= nkpiGroupSize {
		return w.flush()
	}
	return nil
}

// repackNkpi returns a function that writes the archive with the overrides applied.
func (a *Archive) repackNkpi(opts RepackOptions) (func(*bufio.Writer) error, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.file == nil {
		return nil, errArchiveClosed
	}
	fi, err := a.file.Stat()
	if err != nil {
		return nil, err
	}
	keys := a.nkpi.keys
	s, err := readNkpiSections(a.file, fi.Size(), keys)
	if err != nil {
		return nil, err
	}
	switch groups := len(s.groups) / nkpiGroupLen; {
	case s.digest != a.nkpi.digest:
		return nil, errors.New("the PVF has changed on disk since it was opened; open it again")
	case groups == 0 || len(s.names) < nkpiNamesLead:
		return nil, errors.New("the archive is empty")
	case int64(binary.LittleEndian.Uint32(s.groups[(groups-1)*nkpiGroupLen:])) != s.bodyLen || s.bodyAt+s.bodyLen != fi.Size():
		return nil, errors.New("the archive has unknown data after the last group")
	}

	w := &nkpiWriter{
		a: a, st: opts.StringTable, added: map[string]uint32{},
		table: s.table, groups: s.groups, files: len(s.table) / nkpiFileLen, bodyLen: s.bodyLen,
		ascii: nkpiGrowingPool{nkpiStrings: keys.ascii}, wide: nkpiGrowingPool{nkpiStrings: keys.wide},
	}
	if w.st == nil {
		w.st = a.stringTable
	}
	rest := s.names[nkpiNamesLead:]
	if w.ascii.raw, w.ascii.plain, rest, err = keys.ascii.split(keys, rest); err != nil {
		return nil, err
	}
	if w.wide.raw, w.wide.plain, rest, err = keys.wide.split(keys, rest); err != nil {
		return nil, err
	}
	if n := len(w.wide.plain); len(rest) > 0 || n%2 != 0 || !bytes.HasSuffix(w.ascii.plain, []byte{0}) || !bytes.HasSuffix(w.wide.plain, []byte{0, 0}) {
		return nil, errors.New("the string pools have an unknown layout")
	}

	overrides := make(map[string]FileOverride, len(opts.Overrides))
	var added []string
	for _, ov := range opts.Overrides {
		ov.Path = NormalizePath(ov.Path)
		if err := a.CheckOverride(ov); err != nil {
			return nil, err
		}
		if ov.Deleted {
			continue
		}
		if _, dup := overrides[ov.Path]; !dup && !a.Has(ov.Path) {
			added = append(added, ov.Path)
		}
		overrides[ov.Path] = ov
	}
	slices.Sort(added)

	for i, e := range a.entryList {
		ov, ok := overrides[e.Path]
		if !ok {
			continue
		}
		content, err := w.encodeScript(ov.Data)
		if err == nil {
			err = w.store(w.table[i*nkpiFileLen:][:nkpiFileLen], content)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", e.Path, err)
		}
	}
	if err := w.addFiles(s, added, overrides); err != nil {
		return nil, err
	}
	if err := w.flush(); err != nil {
		return nil, err
	}

	ascii, err := w.ascii.encode(keys)
	if err != nil {
		return nil, err
	}
	wide, err := w.wide.encode(keys)
	if err != nil {
		return nil, err
	}
	names := slices.Concat(s.names[:nkpiNamesLead], ascii, wide)
	header := s.header
	for field, v := range map[int]int64{
		nkpiFieldFiles: int64(w.files), nkpiFieldBody: w.bodyLen, nkpiFieldGroups: int64(len(w.groups) / nkpiGroupLen),
		nkpiFieldHash: int64(len(s.hash)), nkpiFieldNames: int64(len(names)),
	} {
		binary.LittleEndian.PutUint32(header[field:], uint32(v))
	}
	keys.crypt(keys.head, nkpiDataSalt, header)
	keys.crypt(keys.hash, nkpiDataSalt, s.hash)
	keys.crypt(keys.grpi, nkpiDataSalt, w.groups)

	return func(out *bufio.Writer) error {
		for _, part := range [][]byte{header, w.table, s.hash, names, w.groups} {
			if _, err := out.Write(part); err != nil {
				return err
			}
		}
		a.mu.RLock()
		defer a.mu.RUnlock()
		if a.file == nil {
			return errArchiveClosed
		}
		if n, err := io.Copy(out, io.NewSectionReader(a.file, s.bodyAt, s.bodyLen)); err != nil {
			return err
		} else if n != s.bodyLen {
			return io.ErrUnexpectedEOF
		}
		_, err := out.Write(w.body)
		return err
	}, nil
}

// nkpiHashLists are the parsed hash section: the name and directory of every file in table order, and
// the distinct strings among them in text order.
type nkpiHashLists struct {
	files []uint32 // pairs
	names []uint32
}

func parseNkpiHash(raw []byte) (*nkpiHashLists, error) {
	list := func(width int64) ([]uint32, error) {
		if len(raw) < 4 {
			return nil, io.ErrUnexpectedEOF
		}
		n := int64(binary.LittleEndian.Uint32(raw)) * width
		if raw = raw[4:]; n*4 > int64(len(raw)) {
			return nil, io.ErrUnexpectedEOF
		}
		out := make([]uint32, n)
		for i := range out {
			out[i] = binary.LittleEndian.Uint32(raw[i*4:])
		}
		raw = raw[n*4:]
		return out, nil
	}
	h := &nkpiHashLists{}
	var err error
	if h.files, err = list(2); err != nil {
		return nil, fmt.Errorf("file hash: %w", err)
	}
	if h.names, err = list(1); err != nil {
		return nil, fmt.Errorf("name hash: %w", err)
	}
	if len(raw) > 0 {
		return nil, fmt.Errorf("%d unknown bytes after the name hash", len(raw))
	}
	return h, nil
}

func (h *nkpiHashLists) encode() []byte {
	out := make([]byte, 0, 8+4*(len(h.files)+len(h.names)))
	out = binary.LittleEndian.AppendUint32(out, uint32(len(h.files)/2))
	for _, v := range h.files {
		out = binary.LittleEndian.AppendUint32(out, v)
	}
	out = binary.LittleEndian.AppendUint32(out, uint32(len(h.names)))
	for _, v := range h.names {
		out = binary.LittleEndian.AppendUint32(out, v)
	}
	return out
}

// compareUTF16 orders strings by UTF-16 code units, which differs from the order of runes for
// characters outside the basic plane.
func compareUTF16(a, b string) int {
	if isPrintableASCII(a) && isPrintableASCII(b) {
		return strings.Compare(a, b)
	}
	return slices.Compare(utf16.Encode([]rune(a)), utf16.Encode([]rune(b)))
}

func (w *nkpiWriter) addFiles(s *nkpiSections, paths []string, overrides map[string]FileOverride) error {
	if len(paths) == 0 {
		return nil
	}
	h, err := parseNkpiHash(s.hash)
	if err != nil {
		return err
	}
	type name struct {
		text string
		ref  uint32
	}
	names := make([]name, len(h.names))
	for i, ref := range h.names {
		text, ok := w.a.stringTable.Get(int(w.a.nkpi.stringIndex(ref)))
		if !ok {
			return fmt.Errorf("name hash: entry %d has no string", i)
		}
		names[i] = name{text, ref}
	}
	find := func(text string) (int, bool) {
		return slices.BinarySearchFunc(names, text, func(n name, t string) int { return compareUTF16(n.text, t) })
	}

	// The directories of the archive can contain capitals, unlike normalized paths.
	dirs := map[string]uint32{}
	for _, p := range paths {
		dirs[path.Dir(p)] = nkpiNoDir
	}
	for i, e := range w.a.entryList {
		dir := path.Dir(e.Path)
		if ref, wanted := dirs[dir]; wanted && ref == nkpiNoDir {
			dirs[dir] = binary.LittleEndian.Uint32(w.table[i*nkpiFileLen+4:])
		}
	}

	var fresh []name
	isFresh := map[uint32]bool{}
	intern := func(text string) (uint32, error) {
		if i, ok := find(text); ok {
			return names[i].ref, nil
		}
		ref, err := w.intern(text)
		if err == nil && !isFresh[ref] {
			isFresh[ref] = true
			fresh = append(fresh, name{text, ref})
		}
		return ref, err
	}
	for _, p := range paths {
		dir, base := path.Split(p)
		dir = strings.TrimSuffix(dir, "/")
		if dirs[dir] == nkpiNoDir {
			if dirs[dir], err = intern(dir); err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
		}
		ref, err := intern(base)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		content, err := w.encodeScript(overrides[p].Data)
		if err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		row := make([]byte, nkpiFileLen)
		binary.LittleEndian.PutUint32(row, ref)
		binary.LittleEndian.PutUint32(row[4:], dirs[dir])
		binary.LittleEndian.PutUint32(row[20:], nkpiScript)
		if err := w.store(row, content); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		w.table = append(w.table, row...)
		w.files++
		h.files = append(h.files, ref, dirs[dir])
	}

	slices.SortFunc(fresh, func(a, b name) int { return compareUTF16(a.text, b.text) })
	merged := make([]uint32, 0, len(names)+len(fresh))
	for _, n := range names {
		for len(fresh) > 0 && compareUTF16(fresh[0].text, n.text) < 0 {
			merged = append(merged, fresh[0].ref)
			fresh = fresh[1:]
		}
		merged = append(merged, n.ref)
	}
	for _, n := range fresh {
		merged = append(merged, n.ref)
	}
	h.names = merged
	s.hash = h.encode()
	return nil
}

// CheckRepacked verifies that this archive is base with the overrides applied, and that nothing else
// has changed. Only NKPI archives support it.
func (a *Archive) CheckRepacked(base *Archive, opts RepackOptions) error {
	if a.nkpi == nil || base.nkpi == nil {
		return errors.New("not an NKPI archive")
	}
	if err := a.checkNkpiLayout(base, opts.Overrides); err != nil {
		return err
	}
	st := opts.StringTable
	if st == nil {
		st = base.stringTable
	}
	edited := make(map[string]bool, len(opts.Overrides))
	for _, ov := range opts.Overrides {
		p := NormalizePath(ov.Path)
		edited[p] = true
		got, err := a.ReadFile(p)
		if ov.Deleted {
			if err == nil {
				return fmt.Errorf("deleted file %q is still present", p)
			}
			continue
		}
		if err != nil {
			return fmt.Errorf("%q: %w", p, err)
		}
		if err := sameScript(ov.Data, st, got, a.stringTable); err != nil {
			return fmt.Errorf("%q does not match the staged content: %w", p, err)
		}
	}
	for i, e := range base.entryList {
		if o := a.entryList[i]; !edited[e.Path] && (o.Path != e.Path || o.DataLen != e.DataLen || o.Checksum != e.Checksum) {
			return fmt.Errorf("%q has changed although it was not edited", e.Path)
		}
	}
	return nil
}

// sameScript compares scripts of two archives. Their strings have different indexes.
func sameScript(want []byte, wantStrings *StringTable, got []byte, gotStrings *StringTable) error {
	if len(want) <= 2 && len(got) <= 2 {
		return nil // the format does not store the header of a script without tokens
	}
	x, err := DecodeTokens(want)
	if err != nil {
		return err
	}
	y, err := DecodeTokens(got)
	if err != nil {
		return err
	}
	if len(x) != len(y) {
		return fmt.Errorf("%d tokens, expected %d", len(y), len(x))
	}
	for i := range x {
		same := x[i] == y[i]
		if kind, ok := nkpiRawType(x[i].Type); ok && nkpiIsString(kind) {
			if x[i].Value == NkpiEmptyString && y[i].Value == NkpiEmptyString {
				same = x[i].Type == y[i].Type
			} else {
				s, found := wantStrings.Get(int(x[i].Value))
				t, stored := gotStrings.Get(int(y[i].Value))
				same = x[i].Type == y[i].Type && found && stored && s == t
			}
		}
		if !same {
			return fmt.Errorf("token %d differs", i)
		}
	}
	return nil
}

// checkNkpiLayout compares the stored sections with those of base.
func (a *Archive) checkNkpiLayout(base *Archive, overrides []FileOverride) error {
	old, err := base.nkpiSections()
	if err != nil {
		return err
	}
	s, err := a.nkpiSections()
	if err != nil {
		return err
	}
	if old.digest != base.nkpi.digest {
		return errors.New("the source PVF has changed on disk")
	}
	if !bytes.Equal(old.header[:nkpiFieldFiles], s.header[:nkpiFieldFiles]) ||
		!bytes.Equal(old.header[nkpiFieldFiles+4:nkpiFieldBody], s.header[nkpiFieldFiles+4:nkpiFieldBody]) {
		return errors.New("unknown header fields have changed")
	}

	edited := make(map[string]bool, len(overrides))
	for _, ov := range overrides {
		edited[NormalizePath(ov.Path)] = true
	}
	if len(s.table) < len(old.table) {
		return errors.New("files are missing from the file table")
	}
	oldGroups := uint32(len(old.groups) / nkpiGroupLen)
	for i, e := range a.entryList {
		row := s.table[i*nkpiFileLen:][:nkpiFileLen]
		if i*nkpiFileLen < len(old.table) {
			was := old.table[i*nkpiFileLen:][:nkpiFileLen]
			if !edited[base.entryList[i].Path] {
				if !bytes.Equal(row, was) {
					return fmt.Errorf("the table row of %q has changed", e.Path)
				}
				continue
			}
			if !bytes.Equal(row[:8], was[:8]) || !bytes.Equal(row[20:], was[20:]) {
				return fmt.Errorf("the name or type of %q has changed", e.Path)
			}
		} else if !edited[e.Path] {
			return fmt.Errorf("unexpected new file %q", e.Path)
		}
		if e.nkpi.size > 0 && e.nkpi.group < oldGroups {
			return fmt.Errorf("%q points into an old group", e.Path)
		}
	}

	if !bytes.HasPrefix(s.groups, old.groups) {
		return errors.New("the old groups have changed")
	}
	if err := sameStrings(old.names, s.names, a.nkpi.keys); err != nil {
		return err
	}
	if err := a.checkNkpiHash(s, old); err != nil {
		return err
	}
	base.mu.RLock()
	defer base.mu.RUnlock()
	a.mu.RLock()
	defer a.mu.RUnlock()
	if base.file == nil || a.file == nil {
		return errArchiveClosed
	}
	was := io.NewSectionReader(base.file, old.bodyAt, old.bodyLen)
	now := io.NewSectionReader(a.file, s.bodyAt, old.bodyLen)
	x, y := make([]byte, 1<<20), make([]byte, 1<<20)
	for {
		n, err := io.ReadFull(was, x)
		m, _ := io.ReadFull(now, y)
		if !bytes.Equal(x[:n], y[:m]) {
			return errors.New("the old data has changed")
		}
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func (a *Archive) nkpiSections() (*nkpiSections, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.file == nil {
		return nil, errArchiveClosed
	}
	fi, err := a.file.Stat()
	if err != nil {
		return nil, err
	}
	return readNkpiSections(a.file, fi.Size(), a.nkpi.keys)
}

// sameStrings reports an error unless the pools of now start with those of was.
func sameStrings(was, now []byte, keys nkpiKeyset) error {
	if !bytes.Equal(was[:nkpiNamesLead], now[:nkpiNamesLead]) {
		return errors.New("the start of the string section has changed")
	}
	was, now = was[nkpiNamesLead:], now[nkpiNamesLead:]
	for _, pool := range []nkpiStrings{keys.ascii, keys.wide} {
		var x, y []byte
		var err error
		if _, x, was, err = pool.split(keys, was); err != nil {
			return err
		}
		if _, y, now, err = pool.split(keys, now); err != nil {
			return err
		}
		if !bytes.HasPrefix(y, x) {
			return fmt.Errorf("the strings of pool %s have changed", pool.key)
		}
	}
	return nil
}

func (a *Archive) checkNkpiHash(s, old *nkpiSections) error {
	h, err := parseNkpiHash(s.hash)
	if err != nil {
		return err
	}
	oldHash, err := parseNkpiHash(old.hash)
	if err != nil {
		return err
	}
	wasNamed := make(map[uint32]bool, len(oldHash.names))
	for _, ref := range oldHash.names {
		wasNamed[ref] = true
	}
	if len(h.files) != 2*len(a.entryList) {
		return fmt.Errorf("the hash lists %d files, expected %d", len(h.files)/2, len(a.entryList))
	}
	used := make(map[uint32]bool, len(h.names))
	for i, e := range a.entryList {
		row := s.table[i*nkpiFileLen:]
		name, dir := binary.LittleEndian.Uint32(row), binary.LittleEndian.Uint32(row[4:])
		if h.files[2*i] != name || h.files[2*i+1] != dir {
			return fmt.Errorf("the hash does not match the table row of %q", e.Path)
		}
		used[name] = true
		if dir != nkpiNoDir {
			used[dir] = true
		}
	}
	prev := ""
	inNames := make(map[uint32]bool, len(h.names))
	for i, ref := range h.names {
		text, ok := a.stringTable.Get(int(a.nkpi.stringIndex(ref)))
		if !ok || i > 0 && compareUTF16(prev, text) >= 0 {
			return fmt.Errorf("the name list is out of order at entry %d", i)
		}
		if !used[ref] && !wasNamed[ref] {
			return fmt.Errorf("the name list contains %q, which no file uses", text)
		}
		inNames[ref] = true
		prev = text
	}
	for ref := range wasNamed {
		if !inNames[ref] {
			text, _ := a.stringTable.Get(int(a.nkpi.stringIndex(ref)))
			return fmt.Errorf("the name list lost %q", text)
		}
	}
	for ref := range used {
		if !inNames[ref] {
			text, _ := a.stringTable.Get(int(a.nkpi.stringIndex(ref)))
			return fmt.Errorf("the name list is missing %q", text)
		}
	}
	return nil
}
