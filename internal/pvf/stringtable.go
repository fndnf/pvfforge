package pvf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

type StringEntry struct {
	Index    int
	RawBytes []byte
	Text     string
}

type StringTable struct {
	// The strings of the archive. They never change, so clones share them and reading needs no lock.
	base       []StringEntry
	baseByText map[string]int

	mu       sync.RWMutex
	encoding Encoding
	entries  []StringEntry // strings added later, numbered from len(base)
	byText   map[string]int
	dirty    bool
}

func NewStringTable(enc Encoding) *StringTable {
	if enc == "" || enc == EncodingAuto {
		enc = EncodingTW
	}
	return &StringTable{
		encoding: enc,
		byText:   make(map[string]int),
	}
}

func ParseStringTable(raw []byte, enc Encoding) (*StringTable, error) {
	rawSlices, err := splitStringTable(raw)
	if err != nil {
		return nil, err
	}
	if enc == "" || enc == EncodingAuto {
		enc = DetectEncoding(rawSlices)
	}
	return decodeStringTable(rawSlices, enc), nil
}

func splitStringTable(raw []byte) ([][]byte, error) {
	if len(raw) < 4 {
		return nil, fmt.Errorf("stringtable.bin too small (%d bytes)", len(raw))
	}
	count := int(binary.LittleEndian.Uint32(raw[0:4]))
	headerEnd := 4 + (count+1)*4
	if count < 0 || headerEnd > len(raw) {
		return nil, fmt.Errorf("invalid stringtable.bin header: count=%d len=%d", count, len(raw))
	}

	rawSlices := make([][]byte, count)
	for i := 0; i < count; i++ {
		off1 := int(binary.LittleEndian.Uint32(raw[4+i*4 : 8+i*4]))
		off2 := int(binary.LittleEndian.Uint32(raw[8+i*4 : 12+i*4]))
		start := off1 + 4
		end := off2 + 4
		if start < headerEnd || end < start || end > len(raw) {
			return nil, fmt.Errorf("stringtable.bin entry %d out of bounds: [%d:%d] len=%d", i, start, end, len(raw))
		}
		buf := make([]byte, end-start)
		copy(buf, raw[start:end])
		rawSlices[i] = buf
	}
	return rawSlices, nil
}

func decodeStringTable(rawSlices [][]byte, enc Encoding) *StringTable {
	entries := make([]StringEntry, len(rawSlices))
	for i, b := range rawSlices {
		txt, _ := DecodeText(b, enc)
		entries[i] = StringEntry{Index: i, RawBytes: b, Text: txt}
	}
	return newBaseStringTable(entries, enc)
}

func newBaseStringTable(entries []StringEntry, enc Encoding) *StringTable {
	st := NewStringTable(enc)
	st.base, st.baseByText = entries, make(map[string]int, len(entries))
	for i := range entries {
		if _, exists := st.baseByText[entries[i].Text]; !exists {
			st.baseByText[entries[i].Text] = i
		}
	}
	return st
}

func (st *StringTable) Encoding() Encoding {
	st.mu.RLock()
	defer st.mu.RUnlock()
	return st.encoding
}

func (st *StringTable) Count() int {
	st.mu.RLock()
	defer st.mu.RUnlock()
	return len(st.base) + len(st.entries)
}

func (st *StringTable) Dirty() bool {
	st.mu.RLock()
	defer st.mu.RUnlock()
	return st.dirty
}

func (st *StringTable) Get(idx int) (string, bool) {
	if idx >= 0 && idx < len(st.base) {
		return st.base[idx].Text, true
	}
	st.mu.RLock()
	defer st.mu.RUnlock()
	idx -= len(st.base)
	if idx < 0 || idx >= len(st.entries) {
		return "", false
	}
	return st.entries[idx].Text, true
}

func (st *StringTable) Lookup(text string) int {
	st.mu.RLock()
	defer st.mu.RUnlock()
	if idx, ok := st.find(text); ok {
		return idx
	}
	return -1
}

func (st *StringTable) find(text string) (int, bool) {
	if idx, ok := st.baseByText[text]; ok {
		return idx, true
	}
	idx, ok := st.byText[text]
	return idx, ok
}

func (st *StringTable) Intern(text string) (int, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if idx, ok := st.find(text); ok {
		return idx, nil
	}
	raw, err := EncodeTextStrict(text, st.encoding)
	if err != nil {
		return -1, err
	}
	idx := len(st.base) + len(st.entries)
	st.entries = append(st.entries, StringEntry{
		Index:    idx,
		RawBytes: raw,
		Text:     text,
	})
	st.byText[text] = idx
	st.dirty = true
	return idx, nil
}

// Clone returns an independent table that shares the strings of the archive.
func (st *StringTable) Clone() *StringTable {
	st.mu.RLock()
	defer st.mu.RUnlock()
	return &StringTable{
		base:       st.base,
		baseByText: st.baseByText,
		encoding:   st.encoding,
		entries:    slices.Clone(st.entries),
		byText:     maps.Clone(st.byText),
		dirty:      st.dirty,
	}
}

func (st *StringTable) Encode() []byte {
	st.mu.RLock()
	defer st.mu.RUnlock()

	entries := slices.Concat(st.base, st.entries)
	count := len(entries)
	dataStart := count*4 + 4
	totalData := 0
	for i := range entries {
		totalData += len(entries[i].RawBytes)
	}

	out := make([]byte, 4+(count+1)*4+totalData)
	binary.LittleEndian.PutUint32(out[0:4], uint32(count))

	cursor := 0
	for i := range entries {
		binary.LittleEndian.PutUint32(out[4+i*4:8+i*4], uint32(dataStart+cursor))
		cursor += len(entries[i].RawBytes)
	}
	binary.LittleEndian.PutUint32(out[4+count*4:8+count*4], uint32(dataStart+cursor))

	writePos := 4 + (count+1)*4
	for i := range entries {
		n := copy(out[writePos:], entries[i].RawBytes)
		writePos += n
	}
	return out
}

type StringView struct {
	mu    sync.RWMutex
	files []*StrFile
}

type StrFile struct {
	Path    string
	Entries map[string]string
}

func NewStringView() *StringView {
	return &StringView{}
}

// LoadStringView reads the .str files listed in n_string.lst. Each file is decoded in its own encoding:
// repacked PVFs mix them. enc is the encoding of the archive.
func LoadStringView(lstData []byte, st *StringTable, enc Encoding, readFile func(path string) ([]byte, error)) (*StringView, error) {
	sv := &StringView{}
	if len(lstData) < 12 || !IsBinaryScript(lstData) {
		return sv, nil
	}
	count := (len(lstData) - 2) / 10
	sv.files = make([]*StrFile, count)
	for i := 0; i < count; i++ {
		off := 2 + i*10
		if off+10 > len(lstData) {
			break
		}
		strIdx := int(binary.LittleEndian.Uint32(lstData[off+6 : off+10]))
		strFilePath, ok := st.Get(strIdx)
		if !ok || strFilePath == "" {
			continue
		}
		sf := &StrFile{
			Path:    NormalizePath(strFilePath),
			Entries: make(map[string]string),
		}
		sv.files[i] = sf
		raw, err := readFile(sf.Path)
		if err != nil || len(raw) == 0 {
			continue
		}
		fileEnc, _ := DetectTextEncoding(raw, enc)
		text, _ := DecodeText(raw, fileEnc)
		ParseStrContent(text, sf.Entries)
	}
	return sv, nil
}

func ParseStrContent(content string, dst map[string]string) {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")
	for _, line := range strings.Split(content, "\n") {
		if len(line) == 0 || strings.HasPrefix(line, "//") {
			continue
		}
		idx := strings.IndexByte(line, '>')
		if idx <= 0 {
			continue
		}
		key := line[:idx]
		val := line[idx+1:]
		if _, exists := dst[key]; !exists {
			dst[key] = val
		}
	}
}

func (sv *StringView) Lookup(strID int, key string) (string, bool) {
	if sv == nil {
		return "", false
	}
	sv.mu.RLock()
	defer sv.mu.RUnlock()
	if strID < 0 || strID >= len(sv.files) || sv.files[strID] == nil {
		return "", false
	}
	val, ok := sv.files[strID].Entries[key]
	return val, ok
}

func (sv *StringView) FileCount() int {
	if sv == nil {
		return 0
	}
	sv.mu.RLock()
	defer sv.mu.RUnlock()
	return len(sv.files)
}

func FormatStrFile(entries map[string]string, keys []string) string {
	var buf bytes.Buffer
	for _, k := range keys {
		buf.WriteString(k)
		buf.WriteByte('>')
		buf.WriteString(entries[k])
		buf.WriteString("\r\n")
	}
	return buf.String()
}
