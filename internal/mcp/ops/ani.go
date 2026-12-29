package ops

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"path"
	"strings"

	"pvfforge/internal/domain"
	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"
)

// binaryANINote tells whether the text of a binary animation can be staged back.
func binaryANINote(anim *domain.ANIAnimation) string {
	if loss := anim.TextLoss(); loss != "" {
		return "decompiled from a compact binary .ani; read-only, because the text is incomplete: " + loss
	}
	return "decompiled from a compact binary .ani; the complete text can be edited and staged back, it is encoded as a binary .ani again"
}

func isBinaryANI(p string, raw []byte) bool {
	return strings.HasSuffix(pvf.NormalizePath(p), ".ani") && domain.IsBinaryANI(raw)
}

func readBinaryANI(raw []byte, enc pvf.Encoding, req ReadRequest) (*ReadResult, error) {
	if !isBinaryANI(req.Path, raw) {
		return nil, nil
	}
	anim, err := domain.ParseANI(raw, nil, nil, enc)
	if err != nil {
		return nil, fmt.Errorf("%q is a binary asset, not text, and cannot be parsed as an animation: %w", pvf.NormalizePath(req.Path), err)
	}
	res := newReadResult(req.Path, domain.DecompileANI(anim), false, req)
	res.BinaryANI, res.Note = true, binaryANINote(anim)
	return res, nil
}

type ANIRequest struct {
	Path        string `json:"path" req:"true" doc:"Virtual path of an .ani file, binary or text."`
	RenderFrame *int   `json:"render_frame,omitempty" doc:"Also render this frame, counted from 0, as a PNG image. Needs the client image packs."`
	StartLine   int    `json:"start_line,omitempty" doc:"First line of the text to return, counted from 1."`
	MaxLines    int    `json:"max_lines,omitempty" doc:"Maximum number of lines of the text (default 2000)."`
}

type ANIResult struct {
	Path       string     `json:"path"`
	Format     string     `json:"format"`
	Note       string     `json:"note,omitempty"`
	FrameCount int        `json:"frame_count"`
	DurationMs int        `json:"duration_ms"`
	Loop       bool       `json:"loop"`
	Shadow     bool       `json:"shadow"`
	Images     []string   `json:"images"`
	Render     *ANIRender `json:"render,omitempty"`

	RenderError string `json:"render_error,omitempty"`
	TotalLines  int    `json:"total_lines"`
	StartLine   int    `json:"start_line"`
	Partial     bool   `json:"partial"`
	Text        string `json:"text"`

	Animation json.RawMessage `json:"animation,omitempty"`
}

type ANIRender struct {
	FrameIndex int    `json:"frame_index"`
	Image      string `json:"image,omitempty"`
	ImageIndex int    `json:"image_index"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	OffsetX    int    `json:"offset_x"`
	OffsetY    int    `json:"offset_y"`
	DelayMs    int    `json:"delay_ms"`
	Additive   bool   `json:"additive,omitempty"`
	PNG        []byte `json:"-"`
}

func (s *Session) ANI(req ANIRequest) (*ANIResult, error) {
	ws, err := s.Workspace()
	if err != nil {
		return nil, err
	}
	p := pvf.NormalizePath(req.Path)
	if !ws.Has(p) {
		return nil, notFound(p, "PVF")
	}
	if !strings.Contains(path.Base(p), ".ani") {
		return nil, fmt.Errorf("%q is not an .ani file", p)
	}
	raw, err := ws.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", p, err)
	}
	anim, err := domain.ParseANI(raw, ws.StringTable(), ws.StringView(), ws.Encoding())
	if err != nil {
		return nil, fmt.Errorf("%q: %w", p, err)
	}
	text := newReadResult(p, domain.DecompileANI(anim), false, ReadRequest{StartLine: req.StartLine, MaxLines: req.MaxLines})
	res := &ANIResult{
		Path: p, Format: "text", FrameCount: len(anim.Frames), Loop: anim.Loop, Shadow: anim.Shadow,
		Images: append([]string{}, anim.ImagePaths...), TotalLines: text.TotalLines, StartLine: text.StartLine, Partial: text.Partial, Text: text.Text,
	}
	switch {
	case anim.RawIsBinary:
		res.Format, res.Note = "binary", binaryANINote(anim)
	case pvf.IsBinaryScript(raw):
		res.Format = "script"
	}
	for i := range anim.Frames {
		res.DurationMs += cmp.Or(max(anim.Frames[i].DelayMs, 0), domain.ANIDefaultDelayMs)
	}
	if res.Animation, err = encodeTree(newTree(anim)); err != nil {
		return nil, err
	}
	if req.RenderFrame == nil || *req.RenderFrame < 0 {
		return res, nil
	}
	if n := *req.RenderFrame; n >= len(anim.Frames) {
		return nil, fmt.Errorf("frame %d does not exist: %q has %d frames, counted from 0", n, p, len(anim.Frames))
	}
	if res.Render, err = s.renderANI(anim, *req.RenderFrame); err != nil {
		res.RenderError = err.Error()
	}
	return res, nil
}

func (s *Session) renderANI(anim *domain.ANIAnimation, index int) (*ANIRender, error) {
	packs, err := s.Packs()
	f := &anim.Frames[index]
	if err != nil && f.ImagePath != "" {
		return nil, err
	}
	frame, err := domain.RenderANIFrame[npk.FrameInfo](anim, index, packs)
	if err != nil {
		if errors.Is(err, npk.ErrImageNotFound) {
			err = fmt.Errorf("%w (the client lacks this image)", err)
		}
		return nil, err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, frame.Image); err != nil {
		return nil, err
	}
	r := &ANIRender{
		FrameIndex: index, ImageIndex: f.ImageIndex, Width: frame.Image.Bounds().Dx(), Height: frame.Image.Bounds().Dy(),
		OffsetX: frame.OffsetX, OffsetY: frame.OffsetY, DelayMs: frame.DelayMs, Additive: frame.Additive, PNG: buf.Bytes(),
	}
	if f.ImagePath != "" {
		r.Image = domain.ResolveANIImagePath(f.ImagePath, packs)
	}
	return r, nil
}
