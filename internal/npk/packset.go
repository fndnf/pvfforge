package npk

import (
	"cmp"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf16"
)

const (
	spritePrefix = "sprite/"

	DefaultFrameCacheEntries = 512

	frameCacheBytes = 256 << 20
	imgCacheEntries = 64
	imgCacheBytes   = 64 << 20
	maxScanWorkers  = 8
)

var ErrImageNotFound = errors.New("npk: image not found")

type PackSet struct {
	dir      string
	npkCount int
	images   map[string]NPKEntry
	paths    []string
	warnings []error

	imgs   *lruCache[string, *lazyIMG]
	frames *lruCache[frameKey, cachedFrame]
}

type frameKey struct {
	path           string
	frame, palette int
}

type cachedFrame struct {
	img  *image.NRGBA
	info FrameInfo
}

type lazyIMG struct {
	once sync.Once
	img  *IMG
	err  error
}

// DNF client load order: first archive in case-insensitive name order wins ("!" patch prefix convention).
func OpenPackSet(dir string) (*PackSet, error) {
	files, err := listNPKFiles(dir)
	if err != nil {
		return nil, err
	}

	type result struct {
		entries []NPKEntry
		err     error
	}
	results := make([]result, len(files))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range min(len(files), maxScanWorkers, max(2, runtime.NumCPU())) {
		wg.Go(func() {
			for i := range jobs {
				results[i].entries, results[i].err = scanNPK(files[i])
			}
		})
	}
	for i := range files {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	s := &PackSet{
		dir:    dir,
		images: map[string]NPKEntry{},
		imgs:   newLRU[string, *lazyIMG](imgCacheEntries, imgCacheBytes),
		frames: newLRU[frameKey, cachedFrame](DefaultFrameCacheEntries, frameCacheBytes),
	}
	for _, r := range results {
		if r.err != nil {
			s.warnings = append(s.warnings, r.err)
			continue
		}
		s.npkCount++
		for _, e := range r.entries {
			key := normalizePath(e.Name)
			if _, dup := s.images[key]; !dup {
				s.images[key] = e
			}
		}
	}
	s.paths = make([]string, 0, len(s.images))
	for p := range s.images {
		s.paths = append(s.paths, p)
	}
	slices.Sort(s.paths)
	return s, nil
}

func listNPKFiles(dir string) ([]string, error) {
	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	type file struct {
		name string
		key  []uint16
	}
	var files []file
	for _, de := range dirEntries {
		if name := de.Name(); !de.IsDir() && strings.EqualFold(filepath.Ext(name), ".npk") {
			files = append(files, file{name, utf16.Encode([]rune(strings.ToUpper(name)))})
		}
	}
	slices.SortFunc(files, func(a, b file) int {
		return cmp.Or(slices.Compare(a.key, b.key), strings.Compare(a.name, b.name))
	})
	paths := make([]string, len(files))
	for i, f := range files {
		paths[i] = filepath.Join(dir, f.name)
	}
	return paths, nil
}

func scanNPK(path string) ([]NPKEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries, _, err := readNPKTable(f, path)
	if err != nil {
		return nil, err
	}
	var head [imgHeaderSize]byte
	kept := entries[:0]
	for _, e := range entries {
		if _, err := f.ReadAt(head[:], e.Offset); err != nil {
			if errors.Is(err, io.EOF) {
				continue
			}
			return nil, err
		}
		if _, _, ok := imgHeader(head[:]); ok {
			kept = append(kept, e)
		}
	}
	return kept, nil
}

func normalizePath(p string) string {
	p = strings.ToLower(strings.TrimSpace(p))
	parts := strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' })
	parts = slices.DeleteFunc(parts, func(s string) bool { return s == "." })
	return strings.Join(parts, "/")
}

func (s *PackSet) lookup(imgPath string) (string, NPKEntry, bool) {
	p := normalizePath(imgPath)
	candidates := [2]string{spritePrefix + p, p}
	if strings.HasPrefix(p, spritePrefix) {
		candidates[0], candidates[1] = candidates[1], candidates[0]
	}
	for _, c := range candidates {
		if e, ok := s.images[c]; ok {
			return c, e, true
		}
	}
	return "", NPKEntry{}, false
}

func (s *PackSet) Dir() string { return s.dir }

func (s *PackSet) Count() (npkCount int, imgCount int) { return s.npkCount, len(s.paths) }

func (s *PackSet) Warnings() []error { return slices.Clone(s.warnings) }

func (s *PackSet) SetFrameCacheSize(entries int) { s.frames.setMaxEntries(entries) }

func (s *PackSet) HasImage(imgPath string) bool {
	_, _, ok := s.lookup(imgPath)
	return ok
}

func (s *PackSet) Entry(imgPath string) (NPKEntry, bool) {
	_, e, ok := s.lookup(imgPath)
	return e, ok
}

func (s *PackSet) ListImages(prefix string, limit int) []string {
	p := normalizePath(prefix)
	if p != "" && (strings.HasSuffix(prefix, "/") || strings.HasSuffix(prefix, `\`)) {
		p += "/"
	}
	if !strings.HasPrefix(p, spritePrefix) && !strings.HasPrefix(spritePrefix, p) {
		p = spritePrefix + p
	}
	start := sort.SearchStrings(s.paths, p)
	end := start
	for end < len(s.paths) && strings.HasPrefix(s.paths[end], p) && (limit <= 0 || end-start < limit) {
		end++
	}
	return slices.Clone(s.paths[start:end])
}

func (s *PackSet) ReadIMG(imgPath string) ([]byte, error) {
	_, e, ok := s.lookup(imgPath)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrImageNotFound, imgPath)
	}
	return ReadNPKEntryData(e)
}

func (s *PackSet) OpenIMG(imgPath string) (*IMG, error) {
	key, e, ok := s.lookup(imgPath)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrImageNotFound, imgPath)
	}
	return s.openEntry(key, e)
}

func (s *PackSet) openEntry(key string, e NPKEntry) (*IMG, error) {
	lazy, ok := s.imgs.get(key)
	if !ok {
		lazy = s.imgs.getOrAdd(key, &lazyIMG{}, e.Size)
	}
	lazy.once.Do(func() {
		data, err := ReadNPKEntryData(e)
		if err == nil {
			lazy.img, err = ParseIMG(data)
		}
		if err != nil {
			lazy.err = fmt.Errorf("npk: %s in %s: %w", key, filepath.Base(e.NPKPath), err)
			s.imgs.remove(key)
		}
	})
	return lazy.img, lazy.err
}

func (s *PackSet) GetFrame(imgPath string, frameIndex, paletteIndex int) (*image.NRGBA, FrameInfo, error) {
	noInfo := FrameInfo{Index: frameIndex, LinkTarget: -1}
	path, e, ok := s.lookup(imgPath)
	if !ok {
		return nil, noInfo, fmt.Errorf("%w: %s", ErrImageNotFound, imgPath)
	}
	key := frameKey{path, frameIndex, paletteIndex}
	if c, ok := s.frames.get(key); ok {
		return c.img, c.info, nil
	}
	m, err := s.openEntry(path, e)
	if err != nil {
		return nil, noInfo, err
	}
	img, info, err := m.DecodeFrame(frameIndex, paletteIndex)
	if err != nil {
		return nil, info, fmt.Errorf("%s: %w", path, err)
	}
	c := s.frames.getOrAdd(key, cachedFrame{img, info}, int64(len(img.Pix)))
	return c.img, c.info, nil
}

func (s *PackSet) GetIcon(iconPath string, frameIndex int) (*image.NRGBA, FrameInfo, error) {
	return s.GetFrame(iconPath, frameIndex, 0)
}

func (s *PackSet) GetIconPNG(iconPath string, frameIndex int) ([]byte, FrameInfo, error) {
	img, info, err := s.GetIcon(iconPath, frameIndex)
	if err != nil {
		return nil, info, err
	}
	data, err := EncodePNG(img)
	return data, info, err
}
