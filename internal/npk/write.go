package npk

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"golang.org/x/text/encoding/simplifiedchinese"
)

const maxNPKBytes = math.MaxInt32

type RawEntry struct {
	Path string
	Data []byte
}

type outEntry struct {
	name  [npkNameSize]byte
	size  int64
	key   any
	write func(io.Writer) error
}

func WriteNPK(outPath string, entries []RawEntry) error {
	out, err := rawEntries(entries)
	if err != nil {
		return err
	}
	return writeNPKFile(outPath, out)
}

func WriteNPKBytes(entries []RawEntry) ([]byte, error) {
	out, err := rawEntries(entries)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := encodeNPK(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func rawEntries(entries []RawEntry) ([]outEntry, error) {
	out := make([]outEntry, len(entries))
	for i, e := range entries {
		name, err := encodeNPKName(e.Path)
		if err != nil {
			return nil, err
		}
		out[i] = outEntry{
			name: name, size: int64(len(e.Data)), key: sha256.Sum256(e.Data),
			write: func(w io.Writer) error { _, err := w.Write(e.Data); return err },
		}
	}
	return out, nil
}

func RepackNPK(srcNPKPath, dstNPKPath string, keep func(imgPath string) bool) (keptCount int, err error) {
	if same, err := sameFile(srcNPKPath, dstNPKPath); err != nil {
		return 0, err
	} else if same {
		return 0, fmt.Errorf("npk: refusing to repack %s onto itself", srcNPKPath)
	}
	f, err := os.Open(srcNPKPath)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return 0, err
	}
	entries, table, err := readNPKTable(f, srcNPKPath)
	if err != nil {
		return 0, err
	}
	var out []outEntry
	for i, e := range entries {
		if !keep(e.Name) {
			continue
		}
		o := sectionEntry(e, st.Size(), func() (io.ReaderAt, error) { return f, nil })
		copy(o.name[:], table[npkHeaderSize+i*npkEntrySize+8:])
		out = append(out, o)
	}
	if len(out) == 0 {
		return 0, nil
	}
	return len(out), writeNPKFile(dstNPKPath, out)
}

func ExtractNPK(outPath string, entries []NPKEntry) error {
	var (
		cur     *os.File
		curPath string
		sizes   = map[string]int64{}
	)
	defer func() {
		if cur != nil {
			cur.Close()
		}
	}()
	out := make([]outEntry, len(entries))
	for i, e := range entries {
		size, ok := sizes[e.NPKPath]
		if !ok {
			st, err := os.Stat(e.NPKPath)
			if err != nil {
				return err
			}
			if same, err := sameFile(e.NPKPath, outPath); err != nil {
				return err
			} else if same {
				return fmt.Errorf("npk: refusing to overwrite source archive %s", outPath)
			}
			size = st.Size()
			sizes[e.NPKPath] = size
		}
		name, err := encodeNPKName(e.Name)
		if err != nil {
			return err
		}
		out[i] = sectionEntry(e, size, func() (io.ReaderAt, error) {
			if cur != nil && curPath == e.NPKPath {
				return cur, nil
			}
			if cur != nil {
				cur.Close()
				cur = nil
			}
			f, err := os.Open(e.NPKPath)
			if err != nil {
				return nil, err
			}
			cur, curPath = f, e.NPKPath
			return f, nil
		})
		out[i].name = name
	}
	return writeNPKFile(outPath, out)
}

type dataKey struct {
	path         string
	offset, size int64
}

func entryKey(e NPKEntry, fileSize int64) dataKey {
	return dataKey{e.NPKPath, e.Offset, max(0, min(e.Size, fileSize-e.Offset))}
}

func sectionEntry(e NPKEntry, fileSize int64, open func() (io.ReaderAt, error)) outEntry {
	key := entryKey(e, fileSize)
	return outEntry{size: key.size, key: key, write: func(w io.Writer) error {
		r, err := open()
		if err != nil {
			return err
		}
		n, err := io.Copy(w, io.NewSectionReader(r, key.offset, key.size))
		if err == nil && n != key.size {
			err = io.ErrUnexpectedEOF
		}
		if err != nil {
			return fmt.Errorf("npk: copy %q from %s: %w", e.Name, e.NPKPath, err)
		}
		return nil
	}}
}

func PackedSize(entries []NPKEntry, fileSize func(npkPath string) int64) int64 {
	total := int64(npkHeaderSize + len(entries)*npkEntrySize + npkChecksumSize)
	seen := make(map[dataKey]bool, len(entries))
	for _, e := range entries {
		if key := entryKey(e, fileSize(e.NPKPath)); !seen[key] {
			seen[key] = true
			total += key.size
		}
	}
	return total
}

func encodeNPK(w io.Writer, entries []outEntry) error {
	pos := int64(npkHeaderSize + len(entries)*npkEntrySize + npkChecksumSize)
	offsets := make([]int64, len(entries))
	placed := make(map[any]int64, len(entries))
	var bodies []outEntry
	for i, e := range entries {
		if e.size == 0 {
			continue
		}
		off, ok := placed[e.key]
		if !ok {
			off = pos
			placed[e.key] = off
			bodies = append(bodies, e)
			pos += e.size
			if pos > maxNPKBytes {
				return fmt.Errorf("npk: archive would exceed the %d byte limit of the format", int64(maxNPKBytes))
			}
		}
		offsets[i] = off
	}
	table := make([]byte, 0, npkHeaderSize+len(entries)*npkEntrySize)
	table = append(table, npkMagic...)
	table = binary.LittleEndian.AppendUint32(table, uint32(len(entries)))
	for i, e := range entries {
		if e.size == 0 {
			offsets[i] = pos
		}
		table = binary.LittleEndian.AppendUint32(table, uint32(offsets[i]))
		table = binary.LittleEndian.AppendUint32(table, uint32(e.size))
		table = append(table, e.name[:]...)
	}
	if _, err := w.Write(table); err != nil {
		return err
	}
	sum := npkChecksum(table)
	if _, err := w.Write(sum[:]); err != nil {
		return err
	}
	for _, e := range bodies {
		if err := e.write(w); err != nil {
			return err
		}
	}
	return nil
}

func writeNPKFile(outPath string, entries []outEntry) (err error) {
	dir := filepath.Dir(outPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".pvfforge-npk-*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			f.Close() // Windows cannot remove open files
			os.Remove(f.Name())
		}
	}()
	bw := bufio.NewWriterSize(f, 1<<20)
	if err := encodeNPK(bw, entries); err != nil {
		return err
	}
	if err := bw.Flush(); err != nil {
		return err
	}
	if err := f.Chmod(0o644); err != nil && runtime.GOOS != "windows" {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), outPath)
}

func encodeNPKName(name string) ([npkNameSize]byte, error) {
	raw := []byte(name)
	if strings.ContainsFunc(name, func(r rune) bool { return r >= 0x80 }) {
		var err error
		if raw, err = simplifiedchinese.GBK.NewEncoder().Bytes(raw); err != nil {
			return npkNameKey, fmt.Errorf("npk: entry name %q cannot be stored as GBK: %w", name, err)
		}
	}
	if len(raw) == 0 || len(raw) >= npkNameSize || bytes.IndexByte(raw, 0) >= 0 {
		return npkNameKey, fmt.Errorf("npk: invalid entry name %q (1 to %d bytes without NUL)", name, npkNameSize-1)
	}
	enc := npkNameKey
	for i, c := range raw {
		enc[i] ^= c
	}
	return enc, nil
}

func sameFile(a, b string) (bool, error) {
	sa, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	sb, err := os.Stat(b)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return os.SameFile(sa, sb), nil
}

func NormalizeImagePath(p string) string { return normalizePath(p) }

type ArchiveEntry struct {
	NPKEntry
	IsIMG     bool
	Effective bool
}

type ArchiveInfo struct {
	Path    string
	Size    int64
	Entries []ArchiveEntry
	Err     error
}

func (s *PackSet) Archives() ([]ArchiveInfo, error) {
	files, err := listNPKFiles(s.dir)
	if err != nil {
		return nil, err
	}
	out := make([]ArchiveInfo, len(files))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(len(files), maxScanWorkers) {
		wg.Go(func() {
			for i := range jobs {
				out[i] = s.archiveInfo(files[i])
			}
		})
	}
	for i := range files {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return out, nil
}

func (s *PackSet) archiveInfo(path string) (a ArchiveInfo) {
	a.Path = path
	f, err := os.Open(path)
	if err != nil {
		a.Err = err
		return a
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		a.Err = err
		return a
	}
	a.Size = st.Size()
	entries, _, err := readNPKTable(f, path)
	if err != nil {
		a.Err = err
		return a
	}
	a.Entries = make([]ArchiveEntry, len(entries))
	for i, e := range entries {

		effective := s.images[normalizePath(e.Name)] == e
		isIMG := effective
		if !isIMG {
			var head [imgHeaderSize]byte
			if _, err := f.ReadAt(head[:], e.Offset); err == nil {
				_, _, isIMG = imgHeader(head[:])
			} else if !errors.Is(err, io.EOF) {
				a.Entries, a.Err = nil, err
				return a
			}
		}
		a.Entries[i] = ArchiveEntry{NPKEntry: e, IsIMG: isIMG, Effective: effective}
	}
	return a
}
