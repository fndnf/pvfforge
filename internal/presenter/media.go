package presenter

import (
	"errors"
	"fmt"
	"image"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"pvfforge/internal/app"
	"pvfforge/internal/domain"
	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"
)

var errMediaNoClient = errors.New("尚未选择客户端 ImagePacks2 目录")

func (p *Presenter) mediaPacks() (*npk.PackSet, error) {
	packs, err := p.svc.Packs()
	if errors.Is(err, app.ErrNoClient) {
		return nil, errMediaNoClient
	}
	return packs, err
}

func mediaTerms(query string) []string {
	return strings.Fields(strings.ReplaceAll(strings.ToLower(query), `\`, "/"))
}

func mediaMatches(terms []string, texts ...string) bool {
	for _, t := range terms {
		found := false
		for _, s := range texts {
			if strings.Contains(s, t) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

type NPKImageRow struct {
	Path string
	NPK  string
	Size int64
}

type NPKCatalog struct {
	Dir      string
	NPKCount int
	rows     []NPKImageRow
	npkKeys  []string
}

func (p *Presenter) NPKCatalog() (*NPKCatalog, error) {
	packs, err := p.mediaPacks()
	if err != nil {
		return nil, err
	}
	paths := packs.ListImages("", 0)
	c := &NPKCatalog{Dir: packs.Dir(), rows: make([]NPKImageRow, 0, len(paths)), npkKeys: make([]string, 0, len(paths))}
	c.NPKCount, _ = packs.Count()
	type name struct{ base, key string }
	names := map[string]name{}
	for _, img := range paths {
		e, ok := packs.Entry(img)
		if !ok {
			continue
		}
		n, ok := names[e.NPKPath]
		if !ok {
			n.base = filepath.Base(e.NPKPath)
			n.key = strings.ToLower(n.base)
			names[e.NPKPath] = n
		}
		c.rows = append(c.rows, NPKImageRow{Path: img, NPK: n.base, Size: e.Size})
		c.npkKeys = append(c.npkKeys, n.key)
	}
	return c, nil
}

func (c *NPKCatalog) Len() int { return len(c.rows) }

func (c *NPKCatalog) Search(query string, limit int) (rows []NPKImageRow, total int) {
	terms := mediaTerms(query)
	if len(terms) == 0 {
		return c.rows[:min(limit, len(c.rows))], len(c.rows)
	}
	for i, r := range c.rows {
		if !mediaMatches(terms, r.Path, c.npkKeys[i]) {
			continue
		}
		if total++; len(rows) < limit {
			rows = append(rows, r)
		}
	}
	return rows, total
}

type NPKImage struct {
	NPKImageRow
	Version  int
	Palettes int
	Frames   []npk.FrameInfo

	packs *npk.PackSet
}

func (p *Presenter) NPKOpenImage(imgPath string) (*NPKImage, error) {
	packs, err := p.mediaPacks()
	if err != nil {
		return nil, err
	}
	e, ok := packs.Entry(imgPath)
	if !ok {
		return nil, fmt.Errorf("客户端中没有这张贴图：%s", imgPath)
	}
	m, err := packs.OpenIMG(imgPath)
	if err != nil {
		return nil, fmt.Errorf("贴图无法解析：%w", err)
	}
	v := &NPKImage{
		NPKImageRow: NPKImageRow{Path: imgPath, NPK: filepath.Base(e.NPKPath), Size: e.Size},
		Version:     m.Version, Palettes: len(m.Palettes), Frames: make([]npk.FrameInfo, m.FrameCount()), packs: packs,
	}
	for i := range v.Frames {
		v.Frames[i], _ = m.Frame(i)
	}
	return v, nil
}

func (v *NPKImage) Decode(frame int) (*image.NRGBA, error) {
	img, _, err := v.packs.GetFrame(v.Path, frame, 0)
	return img, err
}

func NPKFrameFileName(imgPath string, frame int) string {
	base := path.Base(imgPath)
	return fmt.Sprintf("%s_%d.png", strings.TrimSuffix(base, path.Ext(base)), frame)
}

func (v *NPKImage) ExportPNG(frame int, dest string) (string, error) {
	img, err := v.Decode(frame)
	if err != nil {
		return "", err
	}
	data, err := npk.EncodePNG(img)
	if err != nil {
		return "", err
	}
	if filepath.Ext(dest) == "" {

		if dest += ".png"; fileExists(dest) {
			return "", fmt.Errorf("%s 已存在，请选择其他文件名", dest)
		}
	}
	return dest, os.WriteFile(dest, data, 0o644)
}

type MediaANIRow struct {
	Path string
	Size int
}

func (p *Presenter) MediaListANI(query string, limit int) (rows []MediaANIRow, total int, err error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, 0, err
	}
	terms := mediaTerms(query)
	for _, e := range ws.Entries() {
		if !strings.HasSuffix(e.Path, ".ani") || !mediaMatches(terms, e.Path) {
			continue
		}
		rows = append(rows, MediaANIRow{e.Path, e.DataLen})
	}
	slices.SortFunc(rows, func(a, b MediaANIRow) int { return strings.Compare(a.Path, b.Path) })
	total = len(rows)
	return slices.Clone(rows[:min(limit, total)]), total, nil
}

type MediaANI struct {
	Path string
	*domain.ANIAnimation
	Text      string
	Bounds    image.Rectangle
	HasClient bool

	packs *npk.PackSet
}

func (p *Presenter) MediaOpenANI(virtualPath string) (*MediaANI, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	ws, err := p.svc.Workspace()
	if err != nil {
		return nil, err
	}
	norm := pvf.NormalizePath(virtualPath)
	raw, err := ws.ReadFile(norm)
	if err != nil {
		return nil, fmt.Errorf("读取 %s 失败：%w", norm, err)
	}
	anim, err := domain.ParseANI(raw, ws.StringTable(), ws.StringView(), ws.Encoding())
	if err != nil {
		return nil, fmt.Errorf("动画无法解析：%w", err)
	}
	packs, _ := p.mediaPacks()
	return &MediaANI{
		Path: norm, ANIAnimation: anim, Text: domain.DecompileANI(anim),
		Bounds: domain.MeasureANI(anim, packs), HasClient: packs != nil, packs: packs,
	}, nil
}

func (m *MediaANI) Render(frame int) (*domain.ANIRenderedFrame, error) {
	if m.packs == nil && frame >= 0 && frame < len(m.Frames) && m.Frames[frame].ImagePath != "" {
		return nil, errMediaNoClient
	}
	r, err := domain.RenderANIFrame(m.ANIAnimation, frame, m.packs)
	if errors.Is(err, npk.ErrImageNotFound) {
		return nil, fmt.Errorf("客户端缺少贴图 %s", m.Frames[frame].ImagePath)
	}
	return r, err
}
