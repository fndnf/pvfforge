package pvf

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type ContainerFormat string

const (
	FormatLegacy  ContainerFormat = "legacy"
	FormatNewNkpi ContainerFormat = "new_nkpi"
)

var errArchiveClosed = errors.New("pvf archive is closed")

type Entry struct {
	Path       string
	NameBytes  []byte
	NameHash   uint32
	DataLen    int
	Checksum   uint32
	DataOffset int64

	nkpi nkpiFile
}

func (e *Entry) BlockLen() int {
	return AlignedLen(e.DataLen)
}

type Archive struct {
	filePath         string
	format           ContainerFormat
	guid             []byte
	fileVersion      int32
	fileTreeLength   int32
	fileTreeChecksum uint32
	dataBaseOffset   int64
	hasFooter        bool

	entries   map[string]*Entry
	entryList []*Entry

	encoding    Encoding
	stringTable *StringTable
	stringView  *StringView
	nkpi        *nkpiArchive // set if format is FormatNewNkpi

	mu   sync.RWMutex
	file *os.File
}

type OpenOptions struct {
	Encoding Encoding
}

func Open(path string, opts OpenOptions) (*Archive, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open pvf %q: %w", path, err)
	}

	fi, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("stat pvf %q: %w", path, err)
	}
	if fi.Size() < 48 {
		_ = f.Close()
		return nil, fmt.Errorf("pvf file too small (%d bytes)", fi.Size())
	}

	switch magic := readMagic(f); {
	case bytes.Equal(magic, nkpiMagic):
		a, err := openNkpi(path, f, fi.Size(), nkpiNewKeys)
		if err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("open NKPI pvf %q: %w", path, err)
		}
		return a, nil
	case bytes.Equal(magic, oldNkpiMagic):
		a, err := openNkpi(path, f, fi.Size(), nkpiOldKeys)
		if err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("open NKPI pvf %q: %w", path, err)
		}
		return a, nil
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		_ = f.Close()
		return nil, err
	}

	hasFooter := checkFooter(f, fi.Size())
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		_ = f.Close()
		return nil, err
	}

	var guidLen int32
	if err := binary.Read(f, binary.LittleEndian, &guidLen); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("read guidLen: %w", err)
	}
	if guidLen < 0 || guidLen > 1024 {
		_ = f.Close()
		return nil, fmt.Errorf("open pvf %q: %w (guidLen=%d)", path, unreadableHeaderError(hasFooter), guidLen)
	}

	guid := make([]byte, guidLen)
	if _, err := io.ReadFull(f, guid); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("read guid: %w", err)
	}

	var fileVersion int32
	var fileTreeLen int32
	var fileTreeChecksum uint32
	var fileCount int32
	if err := binary.Read(f, binary.LittleEndian, &fileVersion); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("read fileVersion: %w", err)
	}
	if err := binary.Read(f, binary.LittleEndian, &fileTreeLen); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("read fileTreeLength: %w", err)
	}
	if err := binary.Read(f, binary.LittleEndian, &fileTreeChecksum); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("read fileTreeChecksum: %w", err)
	}
	if err := binary.Read(f, binary.LittleEndian, &fileCount); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("read fileCount: %w", err)
	}
	if fileTreeLen <= 0 || fileCount < 0 || int64(fileTreeLen) > fi.Size() {
		_ = f.Close()
		return nil, fmt.Errorf("invalid file tree header: len=%d count=%d", fileTreeLen, fileCount)
	}

	encTree := make([]byte, fileTreeLen)
	if _, err := io.ReadFull(f, encTree); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("read fileTree: %w", err)
	}

	dataBaseOffset, err := f.Seek(0, io.SeekCurrent)
	if err != nil {
		_ = f.Close()
		return nil, err
	}

	decTree := DecryptBlock(encTree, fileTreeChecksum)
	entries := make(map[string]*Entry, fileCount)
	entryList := make([]*Entry, 0, fileCount)

	pos := 0
	for i := 0; i < int(fileCount); i++ {
		if pos+8 > len(decTree) {
			_ = f.Close()
			return nil, fmt.Errorf("truncated fileTree at entry %d", i)
		}
		nameHash := binary.LittleEndian.Uint32(decTree[pos : pos+4])
		nameLen := int(binary.LittleEndian.Uint32(decTree[pos+4 : pos+8]))
		pos += 8
		if nameLen < 0 || pos+nameLen+12 > len(decTree) {
			_ = f.Close()
			return nil, fmt.Errorf("truncated fileTree name at entry %d (nameLen=%d)", i, nameLen)
		}
		nameBytes := make([]byte, nameLen)
		copy(nameBytes, decTree[pos:pos+nameLen])
		pos += nameLen

		dataLen := int(binary.LittleEndian.Uint32(decTree[pos : pos+4]))
		checksum := binary.LittleEndian.Uint32(decTree[pos+4 : pos+8])
		relOffset := int64(binary.LittleEndian.Uint32(decTree[pos+8 : pos+12]))
		pos += 12

		normPath := DecodeFileName(nameBytes)

		key := normPath
		for _, dup := entries[key]; dup; _, dup = entries[key] {
			key += "(diff)"
		}

		e := &Entry{
			Path:       key,
			NameBytes:  nameBytes,
			NameHash:   nameHash,
			DataLen:    dataLen,
			Checksum:   checksum,
			DataOffset: dataBaseOffset + relOffset,
		}
		entries[key] = e
		entryList = append(entryList, e)
	}

	a := &Archive{
		filePath:         path,
		format:           FormatLegacy,
		guid:             guid,
		fileVersion:      fileVersion,
		fileTreeLength:   fileTreeLen,
		fileTreeChecksum: fileTreeChecksum,
		dataBaseOffset:   dataBaseOffset,
		hasFooter:        hasFooter,
		entries:          entries,
		entryList:        entryList,
		file:             f,
	}

	enc := opts.Encoding
	if enc == "" {
		enc = EncodingAuto
	}

	if stBytes, err := a.ReadFile("stringtable.bin"); err == nil && len(stBytes) > 0 {
		strs, err := splitStringTable(stBytes)
		if err != nil {
			_ = a.Close()
			return nil, fmt.Errorf("parse stringtable.bin: %w", err)
		}
		if enc == EncodingAuto {
			enc = a.detectEncoding(strs)
		}
		a.stringTable = decodeStringTable(strs, enc)
		a.encoding = enc
	} else {
		if enc == EncodingAuto {
			enc = EncodingTW
		}
		a.encoding = enc
		a.stringTable = NewStringTable(enc)
	}

	if nstrBytes, err := a.ReadFile("n_string.lst"); err == nil && len(nstrBytes) > 0 {
		sv, _ := LoadStringView(nstrBytes, a.stringTable, a.encoding, a.ReadFile)
		a.stringView = sv
	} else {
		a.stringView = NewStringView()
	}

	return a, nil
}

// detectEncoding judges the string table by the strings that scripts use. The table of a translated PVF
// can hold more leftovers of the previous language than text in use.
func (a *Archive) detectEncoding(strs [][]byte) Encoding {
	const (
		maxVisits    = 40000
		maxScriptLen = 256 << 10
		perScript    = 16 // so that a few long lists cannot outvote the rest
		wantSamples  = 1200
		minSamples   = 50
		stride       = 1000003 // a prime: visits every entry once, spread over the archive
	)
	var samples [][]byte
	seen := make(map[uint32]struct{})
	n := len(a.entryList)
	for i := 0; i < min(n, maxVisits) && len(samples) < wantSamples; i++ {
		e := a.entryList[i*stride%n]
		if e.DataLen < 7 || e.DataLen > maxScriptLen {
			continue
		}
		raw, err := a.ReadEntry(e)
		if err != nil || !IsBinaryScript(raw) {
			continue
		}
		tokens, _ := DecodeTokens(raw)
		taken := 0
		for _, t := range tokens {
			if t.Type != TokenString || int(t.Value) >= len(strs) || !hasHighBytes(strs[t.Value]) {
				continue
			}
			if _, dup := seen[t.Value]; dup {
				continue
			}
			seen[t.Value] = struct{}{}
			samples = append(samples, strs[t.Value])
			if taken++; taken == perScript {
				break
			}
		}
	}
	if len(samples) < minSamples {
		samples = append(samples, a.strFileSamples(wantSamples)...)
	}
	if len(samples) == 0 {
		samples = strs
	}
	return DetectEncoding(samples)
}

// strFileSamples returns non-ASCII lines of .str files. UTF-8 files say nothing about the string table.
func (a *Archive) strFileSamples(limit int) [][]byte {
	var out [][]byte
	for _, e := range a.entryList {
		if !strings.HasSuffix(e.Path, ".str") {
			continue
		}
		raw, err := a.ReadEntry(e)
		if err != nil || utf8.Valid(raw) {
			continue
		}
		for _, line := range bytes.Split(raw, []byte("\n")) {
			if !hasHighBytes(line) {
				continue
			}
			if out = append(out, line); len(out) == limit {
				return out
			}
		}
	}
	return out
}

func (a *Archive) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.file == nil {
		return nil
	}
	err := a.file.Close()
	a.file = nil
	return err
}

func (a *Archive) FilePath() string          { return a.filePath }
func (a *Archive) Format() ContainerFormat   { return a.format }
func (a *Archive) GUID() []byte              { return append([]byte(nil), a.guid...) }
func (a *Archive) FileVersion() int32        { return a.fileVersion }
func (a *Archive) FileCount() int            { return len(a.entryList) }
func (a *Archive) HasFooter() bool           { return a.hasFooter }
func (a *Archive) Encoding() Encoding        { return a.encoding }
func (a *Archive) StringTable() *StringTable { return a.stringTable }
func (a *Archive) StringView() *StringView   { return a.stringView }

// Identity returns bytes that tell archives apart even if their files are equal. Staged changes refer to
// strings by their index, which for NKPI archives depends on more than the content of the files.
func (a *Archive) Identity() []byte {
	if a.nkpi != nil {
		return a.nkpi.digest[:]
	}
	return a.GUID()
}

func (a *Archive) Entry(path string) (*Entry, bool) {
	e, ok := a.entries[NormalizePath(path)]
	return e, ok
}

func (a *Archive) Has(path string) bool {
	_, ok := a.Entry(path)
	return ok
}

func (a *Archive) Entries() []*Entry {
	out := make([]*Entry, len(a.entryList))
	copy(out, a.entryList)
	return out
}

func (a *Archive) ReadFile(path string) ([]byte, error) {
	e, ok := a.Entry(path)
	if !ok {
		return nil, os.ErrNotExist
	}
	return a.ReadEntry(e)
}

func (a *Archive) ReadEntry(e *Entry) ([]byte, error) {
	if a.nkpi != nil {
		return a.readNkpiEntry(e)
	}
	if e.DataLen <= 0 {
		return nil, nil
	}
	blockLen := e.BlockLen()
	encBuf := make([]byte, blockLen)

	a.mu.RLock()
	f := a.file
	if f == nil {
		a.mu.RUnlock()
		return nil, errArchiveClosed
	}
	n, err := f.ReadAt(encBuf, e.DataOffset)
	a.mu.RUnlock()
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("read entry %q at %d: %w", e.Path, e.DataOffset, err)
	}
	if n != blockLen {
		return nil, fmt.Errorf("short read for %q: got %d want %d", e.Path, n, blockLen)
	}

	plain := DecryptBlock(encBuf, e.Checksum)
	return plain[:e.DataLen], nil
}

func (a *Archive) ReadEntryRawEncrypted(e *Entry) ([]byte, error) {
	blockLen := e.BlockLen()
	if blockLen == 0 {
		return nil, nil
	}
	encBuf := make([]byte, blockLen)
	a.mu.RLock()
	f := a.file
	if f == nil {
		a.mu.RUnlock()
		return nil, errArchiveClosed
	}
	n, err := f.ReadAt(encBuf, e.DataOffset)
	a.mu.RUnlock()
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("read raw entry %q: %w", e.Path, err)
	}
	if n != blockLen {
		return nil, fmt.Errorf("short raw read for %q: got %d want %d", e.Path, n, blockLen)
	}
	return encBuf, nil
}

type FileOverride struct {
	Path    string
	Data    []byte
	Deleted bool
}

type RepackOptions struct {
	Overrides      []FileOverride
	StringTable    *StringTable
	CreateBackup   bool
	AllowOverwrite bool
}

func (a *Archive) Repack(destPath string, opts RepackOptions) error {
	if destPath == "" {
		return errors.New("destination path is required")
	}

	absDest, err := filepath.Abs(destPath)
	if err != nil {
		return err
	}
	absSrc, _ := filepath.Abs(a.filePath)
	sameFile := absSrc != "" && strings.EqualFold(absDest, absSrc)

	if _, err := os.Stat(absDest); err == nil && !opts.AllowOverwrite {
		return fmt.Errorf("destination %q already exists (pass AllowOverwrite=true or choose a new output path)", absDest)
	}

	if a.nkpi != nil {
		if sameFile {
			return nkpiLimit("只能另存为新文件，不能覆盖原 PVF")
		}
		write, err := a.repackNkpi(opts)
		if err != nil {
			return err
		}
		return a.writeDest(absDest, false, opts, write)
	}

	overrideMap := make(map[string]FileOverride, len(opts.Overrides))
	for _, ov := range opts.Overrides {
		norm := NormalizePath(ov.Path)
		ov.Path = norm
		overrideMap[norm] = ov
	}
	if opts.StringTable != nil && opts.StringTable.Dirty() {
		if _, explicit := overrideMap["stringtable.bin"]; !explicit {
			overrideMap["stringtable.bin"] = FileOverride{
				Path: "stringtable.bin",
				Data: opts.StringTable.Encode(),
			}
		}
	}

	type packItem struct {
		nameBytes []byte
		nameHash  uint32
		dataLen   int
		checksum  uint32
		blockLen  int
		srcEntry  *Entry
		plainData []byte
	}

	items := make([]packItem, 0, len(a.entryList)+len(overrideMap))
	seen := make(map[string]struct{}, len(a.entryList)+len(overrideMap))

	for _, e := range a.entryList {
		seen[e.Path] = struct{}{}
		if ov, modified := overrideMap[e.Path]; modified {
			if ov.Deleted {
				continue
			}
			padded := padTo4(ov.Data)
			cs := e.NameHash
			if len(padded) > 0 {
				cs = CreateBuffKey(padded, len(padded), e.NameHash)
			}
			items = append(items, packItem{
				nameBytes: e.NameBytes,
				nameHash:  e.NameHash,
				dataLen:   len(ov.Data),
				checksum:  cs,
				blockLen:  len(padded),
				plainData: padded,
			})
			continue
		}
		items = append(items, packItem{
			nameBytes: e.NameBytes,
			nameHash:  e.NameHash,
			dataLen:   e.DataLen,
			checksum:  e.Checksum,
			blockLen:  e.BlockLen(),
			srcEntry:  e,
		})
	}

	for norm, ov := range overrideMap {
		if _, existed := seen[norm]; existed || ov.Deleted {
			continue
		}
		nameBytes, err := EncodeFileName(norm)
		if err != nil {
			return fmt.Errorf("encode filename %q: %w", norm, err)
		}
		nh := NameHash(nameBytes)
		padded := padTo4(ov.Data)
		cs := nh
		if len(padded) > 0 {
			cs = CreateBuffKey(padded, len(padded), nh)
		}
		items = append(items, packItem{
			nameBytes: nameBytes,
			nameHash:  nh,
			dataLen:   len(ov.Data),
			checksum:  cs,
			blockLen:  len(padded),
			plainData: padded,
		})
	}

	// Sort deterministically by NameHash ascending (matching Legacy PVF spec).
	sort.SliceStable(items, func(i, j int) bool {
		return items[i].nameHash < items[j].nameHash
	})

	rawTreeSize := 0
	for i := range items {
		rawTreeSize += len(items[i].nameBytes) + 20
	}
	alignedTreeSize := AlignedLen(rawTreeSize)
	treeBuf := make([]byte, alignedTreeSize)

	pos := 0
	var relOffset uint32
	for i := range items {
		it := &items[i]
		binary.LittleEndian.PutUint32(treeBuf[pos:pos+4], it.nameHash)
		binary.LittleEndian.PutUint32(treeBuf[pos+4:pos+8], uint32(len(it.nameBytes)))
		pos += 8
		copy(treeBuf[pos:pos+len(it.nameBytes)], it.nameBytes)
		pos += len(it.nameBytes)
		binary.LittleEndian.PutUint32(treeBuf[pos:pos+4], uint32(it.dataLen))
		binary.LittleEndian.PutUint32(treeBuf[pos+4:pos+8], it.checksum)
		binary.LittleEndian.PutUint32(treeBuf[pos+8:pos+12], relOffset)
		pos += 12
		relOffset += uint32(it.blockLen)
	}

	treeChecksum := CreateBuffKey(treeBuf, alignedTreeSize, uint32(len(items)))
	encTree := EncryptBlock(treeBuf, treeChecksum)

	return a.writeDest(absDest, sameFile, opts, func(bw *bufio.Writer) error {
		if err := binary.Write(bw, binary.LittleEndian, int32(len(a.guid))); err != nil {
			return err
		}
		if _, err := bw.Write(a.guid); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, a.fileVersion); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, int32(alignedTreeSize)); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, treeChecksum); err != nil {
			return err
		}
		if err := binary.Write(bw, binary.LittleEndian, int32(len(items))); err != nil {
			return err
		}
		if _, err := bw.Write(encTree); err != nil {
			return err
		}

		for i := range items {
			it := &items[i]
			if it.blockLen == 0 {
				continue
			}
			if it.srcEntry != nil {
				rawEnc, err := a.ReadEntryRawEncrypted(it.srcEntry)
				if err != nil {
					return err
				}
				if _, err := bw.Write(rawEnc); err != nil {
					return err
				}
			} else {
				encBlock := EncryptBlock(it.plainData, it.checksum)
				if _, err := bw.Write(encBlock); err != nil {
					return err
				}
			}
		}

		_, err := bw.Write(FooterSignature)
		return err
	})
}

// writeDest writes the archive next to its destination and moves it there once it is complete.
func (a *Archive) writeDest(absDest string, sameFile bool, opts RepackOptions, write func(*bufio.Writer) error) error {
	destDir := filepath.Dir(absDest)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	tmpFile, err := os.CreateTemp(destDir, ".pvfforge-repack-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp repack file: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = tmpFile.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	bw := bufio.NewWriterSize(tmpFile, 1<<20)
	if err := write(bw); err != nil {
		return err
	}
	if err := bw.Flush(); err != nil {
		return err
	}
	if err := tmpFile.Sync(); err != nil {
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}

	// If overwriting the source file on Windows, close our open read handle before rename.
	if sameFile {
		_ = a.Close()
	}

	if opts.CreateBackup {
		if _, err := os.Stat(absDest); err == nil {
			bakPath := fmt.Sprintf("%s.%s.bak", absDest, time.Now().Format("20060102-150405"))
			if err := copyFile(absDest, bakPath); err != nil {
				return fmt.Errorf("create backup %q: %w", bakPath, err)
			}
		}
	}

	if err := replaceFile(tmpPath, absDest); err != nil {
		return fmt.Errorf("replace destination %q (check if file is locked by another process): %w", absDest, err)
	}
	cleanupTmp = false
	return nil
}

func CreateSyntheticArchive(destPath string, guid []byte, fileVersion int32, files map[string][]byte) error {
	if len(guid) == 0 {
		guid = []byte("pvfforge-synthetic-guid-000000000000")
	}
	dummy := &Archive{
		guid:        guid,
		fileVersion: fileVersion,
	}
	overrides := make([]FileOverride, 0, len(files))
	for p, data := range files {
		overrides = append(overrides, FileOverride{Path: p, Data: data})
	}
	return dummy.Repack(destPath, RepackOptions{
		Overrides:      overrides,
		AllowOverwrite: true,
	})
}

func padTo4(data []byte) []byte {
	if len(data) == 0 {
		return nil
	}
	aligned := AlignedLen(len(data))
	if len(data) == aligned {
		return data
	}
	out := make([]byte, aligned)
	copy(out, data)
	return out
}

func checkFooter(f *os.File, size int64) bool {
	if size < int64(len(FooterSignature)) {
		return false
	}
	buf := make([]byte, len(FooterSignature))
	if _, err := f.ReadAt(buf, size-int64(len(FooterSignature))); err != nil {
		return false
	}
	return bytes.Equal(buf, FooterSignature)
}

var (
	// ErrEncryptedHeader means the file is a pvfUtility pack whose header was scrambled afterwards.
	ErrEncryptedHeader = errors.New("PVF 文件头已被加密（常见于客户端自带的 Script.pvf），请改用未加密的 Script.pvf，例如服务端使用的那份")
	ErrOldNkpi         = errors.New("这是使用旧密钥的 NKPI 格式 PVF，PvfForge 目前只支持 DNF90 等新版客户端使用的 NKPI 格式和旧版 Script.pvf")
	ErrUnknownHeader   = errors.New("无法识别的 PVF 文件头：文件可能已加密、已损坏，或不是 Script.pvf，请改用未加密的 Script.pvf")
)

func unreadableHeaderError(hasFooter bool) error {
	if hasFooter {
		return ErrEncryptedHeader
	}
	return ErrUnknownHeader
}

// The header of an NKPI container is encrypted with a fixed key, so its signature always turns into the
// same bytes on disk.
var (
	nkpiMagic    = []byte{0x22, 0x25, 0xe8, 0x33}
	oldNkpiMagic = []byte{0xa5, 0x2e, 0x97, 0xc3}
)

func readMagic(f *os.File) []byte {
	magic := make([]byte, 4)
	if _, err := f.ReadAt(magic, 0); err != nil {
		return nil
	}
	return magic
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func replaceFile(tmpPath, destPath string) error {
	if err := os.Rename(tmpPath, destPath); err == nil {
		return nil
	}
	// On Windows, os.Rename fails when destPath already exists.
	if err := os.Remove(destPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.Rename(tmpPath, destPath)
}
