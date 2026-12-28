package ops

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"pvfforge/internal/npk"
)

type NPKListRequest struct {
	Filter string `json:"filter,omitempty" doc:"Text contained in the IMG path or the NPK file name, e.g. item/weapon or sprite_interface."`
	Offset int    `json:"offset,omitempty" doc:"Number of matches to skip."`
	Limit  int    `json:"limit,omitempty" doc:"Maximum number of images (default 100)."`
}

type NPKImage struct {
	Path   string `json:"path"`
	NPK    string `json:"npk"`
	Frames int    `json:"frames"`
	Size   int64  `json:"size"`

	Shadowed bool `json:"shadowed,omitempty"`
}

type NPKListResult struct {
	Dir      string     `json:"dir"`
	NPKCount int        `json:"npk_count"`
	NPKMatch int        `json:"npk_match"`
	Total    int        `json:"total"`
	Offset   int        `json:"offset"`
	Images   []NPKImage `json:"images"`
	Warnings []string   `json:"warnings,omitempty"`
}

func (s *Session) NPKList(req NPKListRequest) (*NPKListResult, error) {
	packs, err := s.Packs()
	if err != nil {
		return nil, err
	}
	archives, err := packs.Archives()
	if err != nil {
		return nil, err
	}
	type match struct {
		NPKImage
		entry npk.NPKEntry
	}
	res := &NPKListResult{Dir: packs.Dir(), NPKCount: len(archives), Images: []NPKImage{}}
	filter := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(req.Filter), `\`, "/"))
	var all []match
	for _, a := range archives {
		file := filepath.Base(a.Path)
		if a.Err != nil {
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s cannot be read: %v", file, a.Err))
			continue
		}
		before, named := len(all), strings.Contains(strings.ToLower(file), filter)
		for _, e := range a.Entries {
			if p := npk.NormalizeImagePath(e.Name); e.IsIMG && (named || strings.Contains(p, filter)) {
				all = append(all, match{NPKImage{Path: p, NPK: file, Size: e.Size, Shadowed: !e.Effective}, e.NPKEntry})
			}
		}
		if len(all) > before {
			res.NPKMatch++
		}
	}

	slices.SortStableFunc(all, func(a, b match) int { return strings.Compare(a.Path, b.Path) })
	res.Total, res.Offset = len(all), min(max(req.Offset, 0), len(all))
	all = all[res.Offset:]
	if req.Limit > 0 {
		all = all[:min(len(all), req.Limit)]
	}

	order := make([]int, len(all))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int {
		x, y := all[a].entry, all[b].entry
		return cmp.Or(strings.Compare(x.NPKPath, y.NPKPath), cmp.Compare(x.Offset, y.Offset))
	})
	var f *os.File
	defer func() { f.Close() }()
	for _, i := range order {
		e := all[i].entry
		if f == nil || f.Name() != e.NPKPath {
			f.Close()
			if f, err = os.Open(e.NPKPath); err != nil {
				return nil, err
			}
		}
		if all[i].Frames, err = imgFrameCount(f, e.Offset); err != nil {
			return nil, fmt.Errorf("%s in %s: %w", all[i].Path, all[i].NPK, err)
		}
	}
	for _, m := range all {
		res.Images = append(res.Images, m.NPKImage)
	}
	return res, nil
}

func imgFrameCount(f *os.File, offset int64) (int, error) {
	var head [32]byte
	if _, err := f.ReadAt(head[:], offset); err != nil {
		return 0, err
	}
	if !bytes.HasPrefix(head[:], []byte("Neople Im")) {
		return 0, npk.ErrNotIMG
	}
	return int(int32(binary.LittleEndian.Uint32(head[28:]))), nil
}
