package slimming

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"runtime"
	"strings"
	"sync"

	"pvfforge/internal/pvf"
	"pvfforge/internal/workspace"
)

const stringTablePath = "stringtable.bin"

func scanFiles(ws *workspace.Workspace, entries []*pvf.Entry, newWorker func() func(i int, raw []byte)) []string {
	const batch = 128
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		warnings []string
	)
	jobs := make(chan int, 64)
	for range max(2, runtime.NumCPU()) {
		visit := newWorker()
		wg.Go(func() {
			for start := range jobs {
				for i := start; i < min(start+batch, len(entries)); i++ {
					if entries[i].Path == stringTablePath {
						continue
					}
					raw, err := ws.ReadFile(entries[i].Path)
					if err != nil {
						mu.Lock()
						warnings = append(warnings, fmt.Sprintf("%s: %v", entries[i].Path, err))
						mu.Unlock()
						continue
					}
					visit(i, raw)
				}
			}
		})
	}
	for start := 0; start < len(entries); start += batch {
		jobs <- start
	}
	close(jobs)
	wg.Wait()
	return warnings
}

func eachStringToken(raw []byte, fn func(t pvf.ScriptType, idx uint32)) {
	for i := 2; i+5 <= len(raw); i += 5 {
		switch t := pvf.ScriptType(raw[i]); t {
		case pvf.TokenSection, pvf.TokenCommand, pvf.TokenString, pvf.TokenCommandSeparator, pvf.TokenStringLink:
			fn(t, binary.LittleEndian.Uint32(raw[i+1:]))
		}
	}
}

func parseANI(raw []byte) (images [][]byte, ok bool) {
	if len(raw) < 4 {
		return nil, false
	}
	n, pos := int(binary.LittleEndian.Uint16(raw[2:])), 4
	for range n {
		if pos+4 > len(raw) {
			return nil, false
		}
		size := int64(binary.LittleEndian.Uint32(raw[pos:]))
		pos += 4
		if size > 1024 || int64(pos)+size > int64(len(raw)) {
			return nil, false
		}
		images = append(images, raw[pos:pos+int(size)])
		pos += int(size)
	}
	return images, true
}

func findPaths(raw []byte, exts []string, fn func(p []byte)) {
	for i := 0; i < len(raw); i++ {
		if raw[i] != '.' {
			continue
		}
		end := 0
		for _, x := range exts {
			if len(raw)-i >= len(x) && bytes.EqualFold(raw[i:i+len(x)], []byte(x)) {
				end = i + len(x)
				break
			}
		}
		if end == 0 || end < len(raw) && isWordByte(raw[end]) {
			continue
		}
		start := i
		for start > 0 && !isPathDelimiter(raw[start-1]) {
			start--
		}
		p := raw[start:end]
		if !hasOpenDelimiter(raw, start, end) {
			p = p[bytes.LastIndexByte(p, ' ')+1:]
		}
		if len(p) > 0 {
			fn(p)
		}
		i = end - 1
	}
}

func hasOpenDelimiter(raw []byte, start, end int) bool {
	if start == 0 {
		return false
	}
	switch q := raw[start-1]; q {
	case '"', '\'', '`':
		return end < len(raw) && raw[end] == q
	case '\t', '\r', '\n':
		return false
	default:
		return q < ' '
	}
}

func isWordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_'
}

func isPathDelimiter(c byte) bool {
	return c < ' ' || c == 0x7f || strings.IndexByte("\"'`<>|*?:;,=()[]{}", c) >= 0
}
