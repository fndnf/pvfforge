package npk

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"

	"golang.org/x/text/encoding/simplifiedchinese"
)

const (
	npkMagic         = "NeoplePack_Bill\x00"
	npkHeaderSize    = len(npkMagic) + 4
	npkNameSize      = 256
	npkEntrySize     = 4 + 4 + npkNameSize
	npkChecksumSize  = sha256.Size
	npkChecksumBlock = 17

	maxEntryBytes = 1 << 30
)

var (
	ErrNotNPK = errors.New("npk: not a NeoplePack_Bill archive")

	ErrChecksum = errors.New("npk: header checksum mismatch")
)

var npkNameKey = func() (key [npkNameSize]byte) {
	const suffix = "DNF"
	n := copy(key[:], "puchikon@neople dungeon and fighter ")
	for i := n; i < npkNameSize-1; i++ {
		key[i] = suffix[i%len(suffix)]
	}
	return key
}()

type NPKEntry struct {
	NPKPath string
	Index   int
	Name    string
	Offset  int64
	Size    int64
}

// The header SHA-256 block is intentionally not enforced because community patches routinely omit or corrupt it.
func ReadNPKIndex(npkPath string) ([]NPKEntry, error) {
	f, err := os.Open(npkPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries, _, err := readNPKTable(f, npkPath)
	return entries, err
}

func VerifyNPKHeader(npkPath string) error {
	f, err := os.Open(npkPath)
	if err != nil {
		return err
	}
	defer f.Close()
	_, table, err := readNPKTable(f, npkPath)
	if err != nil {
		return err
	}
	var stored [npkChecksumSize]byte
	if _, err := f.ReadAt(stored[:], int64(len(table))); err != nil {
		if errors.Is(err, io.EOF) {
			return ErrChecksum
		}
		return err
	}
	if stored != npkChecksum(table) {
		return ErrChecksum
	}
	return nil
}

func npkChecksum(table []byte) [sha256.Size]byte {
	return sha256.Sum256(table[:len(table)/npkChecksumBlock*npkChecksumBlock])
}

func ReadNPKEntryData(entry NPKEntry) ([]byte, error) {
	f, err := os.Open(entry.NPKPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if entry.Offset < 0 || entry.Offset >= st.Size() {
		return nil, fmt.Errorf("npk: entry %q in %s: offset %d outside file of %d bytes", entry.Name, entry.NPKPath, entry.Offset, st.Size())
	}
	size := min(entry.Size, st.Size()-entry.Offset)
	if size <= 0 || size > maxEntryBytes {
		return nil, fmt.Errorf("npk: entry %q in %s: invalid size %d", entry.Name, entry.NPKPath, entry.Size)
	}
	buf := make([]byte, size)
	if _, err := io.ReadFull(io.NewSectionReader(f, entry.Offset, size), buf); err != nil {
		return nil, fmt.Errorf("npk: entry %q in %s: %w", entry.Name, entry.NPKPath, err)
	}
	return buf, nil
}

func readNPKTable(f *os.File, npkPath string) ([]NPKEntry, []byte, error) {
	st, err := f.Stat()
	if err != nil {
		return nil, nil, err
	}
	var head [npkHeaderSize]byte
	if _, err := f.ReadAt(head[:], 0); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, nil, fmt.Errorf("%w: %s", ErrNotNPK, npkPath)
		}
		return nil, nil, err
	}
	if !bytes.HasPrefix(head[:], []byte(npkMagic)) {
		return nil, nil, fmt.Errorf("%w: %s", ErrNotNPK, npkPath)
	}
	count := int64(int32(binary.LittleEndian.Uint32(head[len(npkMagic):])))
	tableEnd := int64(npkHeaderSize) + count*int64(npkEntrySize)
	if count < 0 || tableEnd > st.Size() {
		return nil, nil, fmt.Errorf("npk: %s: entry count %d does not fit in file of %d bytes", npkPath, count, st.Size())
	}
	table := make([]byte, tableEnd)
	if _, err := io.ReadFull(io.NewSectionReader(f, 0, tableEnd), table); err != nil {
		return nil, nil, fmt.Errorf("npk: %s: %w", npkPath, err)
	}
	entries := make([]NPKEntry, count)
	for i := range entries {
		rec := table[npkHeaderSize+i*npkEntrySize:][:npkEntrySize]
		entries[i] = NPKEntry{
			NPKPath: npkPath,
			Index:   i,
			Name:    decodeNPKName(rec[8:]),
			Offset:  int64(binary.LittleEndian.Uint32(rec[0:])),
			Size:    int64(binary.LittleEndian.Uint32(rec[4:])),
		}
	}
	return entries, table, nil
}

func decodeNPKName(raw []byte) string {
	var name [npkNameSize]byte
	n, ascii := 0, true
	for ; n < len(raw) && n < npkNameSize; n++ {
		c := raw[n] ^ npkNameKey[n]
		if c == 0 {
			break
		}
		if c >= 0x80 {
			ascii = false
		}
		name[n] = c
	}
	if !ascii {
		if s, err := simplifiedchinese.GBK.NewDecoder().Bytes(name[:n]); err == nil {
			return string(s)
		}
	}
	return string(name[:n])
}
