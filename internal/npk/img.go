package npk

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"sync"
)

const (
	imgMagic        = "Neople Img File\x00"
	imgMagicV1      = "Neople Image File\x00"
	imgHeaderSize   = 32
	imgTextureSize  = 7 * 4
	imgMinFrameSize = 2 * 4

	maxTextureSide   = 1 << 14
	maxTexturePixels = 1 << 26
)

var (
	ErrNotIMG = errors.New("npk: not a Neople IMG file")

	ErrFrameIndex = errors.New("npk: frame index out of range")

	ErrPaletteIndex = errors.New("npk: palette index out of range")

	ErrLink = errors.New("npk: broken link frame")

	errIMGTruncated = errors.New("npk: truncated IMG data")
)

type ColorFormat int32

const (
	FormatARGB1555 ColorFormat = 0x0E
	FormatARGB4444 ColorFormat = 0x0F
	FormatARGB8888 ColorFormat = 0x10
	FormatLink     ColorFormat = 0x11
	FormatDXT1     ColorFormat = 0x12
	FormatDXT3     ColorFormat = 0x13
	FormatDXT5     ColorFormat = 0x14
)

func (f ColorFormat) String() string {
	switch f {
	case FormatARGB1555:
		return "ARGB1555"
	case FormatARGB4444:
		return "ARGB4444"
	case FormatARGB8888:
		return "ARGB8888"
	case FormatLink:
		return "LINK"
	case FormatDXT1:
		return "DXT1"
	case FormatDXT3:
		return "DXT3"
	case FormatDXT5:
		return "DXT5"
	}
	return fmt.Sprintf("0x%02X", int32(f))
}

func (f ColorFormat) valid() bool { return f >= FormatARGB1555 && f <= FormatDXT5 }

func (f ColorFormat) bytesPerPixel() int {
	if f == FormatARGB8888 {
		return 4
	}
	return 2
}

const compressNone int32 = 5

type FrameInfo struct {
	Index        int
	Width        int
	Height       int
	X            int
	Y            int
	CanvasWidth  int
	CanvasHeight int
	IsLink       bool
	LinkTarget   int
	ColorFormat  ColorFormat
}

type IMG struct {
	Version  int
	Palettes [][]color.NRGBA

	frames   []imgFrame
	textures []imgTexture

	mu         sync.Mutex
	sheet      *image.NRGBA
	sheetIndex int
}

type imgFrame struct {
	format        ColorFormat
	compress      int32
	width, height int
	x, y          int
	canvasW       int
	canvasH       int
	length        int
	link          int
	data          []byte
	atlas         *atlasRect
}

type atlasRect struct {
	texture                  int
	left, top, right, bottom int
	rotated                  bool
}

type imgTexture struct {
	format        ColorFormat
	length        int
	fullLength    int
	width, height int
	data          []byte
}

type imgReader struct {
	data []byte
	pos  int
	err  error
}

func (r *imgReader) int32() int32 {
	b := r.bytes(4)
	if r.err != nil {
		return 0
	}
	return int32(binary.LittleEndian.Uint32(b))
}

func (r *imgReader) int() int { return int(r.int32()) }

func (r *imgReader) bytes(n int) []byte {
	if r.err != nil {
		return nil
	}
	if n < 0 || n > len(r.data)-r.pos {
		r.err = errIMGTruncated
		return nil
	}
	b := r.data[r.pos : r.pos+n]
	r.pos += n
	return b
}

func (r *imgReader) payload(n int) []byte {
	if r.err != nil {
		return nil
	}
	return r.bytes(max(0, min(n, len(r.data)-r.pos)))
}

func (r *imgReader) count(minElemSize int) int {
	n := r.int()
	if r.err == nil && (n < 0 || n > (len(r.data)-r.pos)/minElemSize) {
		r.err = errIMGTruncated
	}
	if r.err != nil {
		return 0
	}
	return n
}

func (r *imgReader) palette() []color.NRGBA {
	raw := r.bytes(r.count(4) * 4)
	pal := make([]color.NRGBA, len(raw)/4)
	for i := range pal {
		pal[i] = color.NRGBA{R: raw[i*4], G: raw[i*4+1], B: raw[i*4+2], A: raw[i*4+3]}
	}
	return pal
}

func imgHeader(b []byte) (version, frames int, ok bool) {
	if len(b) < imgHeaderSize {
		return 0, 0, false
	}
	v1 := bytes.HasPrefix(b, []byte(imgMagicV1))
	if !v1 && !bytes.HasPrefix(b, []byte(imgMagic)) {
		return 0, 0, false
	}
	version = int(int32(binary.LittleEndian.Uint32(b[24:])))
	if v1 {
		version = 1
	}
	return version, int(int32(binary.LittleEndian.Uint32(b[28:]))), true
}

func ParseIMG(data []byte) (*IMG, error) {
	version, count, ok := imgHeader(data)
	if !ok {
		return nil, ErrNotIMG
	}
	r := &imgReader{data: data, pos: imgHeaderSize}
	if count < 0 || count > (len(data)-r.pos)/imgMinFrameSize {
		return nil, fmt.Errorf("%w: %d frames in %d bytes", errIMGTruncated, count, len(data))
	}
	m := &IMG{Version: version, frames: make([]imgFrame, count)}

	switch version {
	case 1, 2:
	case 4:
		m.Palettes = [][]color.NRGBA{r.palette()}
	case 5:
		textures := r.int()
		r.int()
		m.Palettes = [][]color.NRGBA{r.palette()}
		if r.err == nil && (textures < 0 || textures > (len(data)-r.pos)/imgTextureSize) {
			r.err = errIMGTruncated
		}
		if r.err != nil {
			return nil, r.err
		}
		m.textures = make([]imgTexture, textures)
		for i := range m.textures {
			t := &m.textures[i]
			r.int()
			t.format = ColorFormat(r.int32())
			r.int()
			t.length = r.int()
			t.fullLength = r.int()
			t.width, t.height = r.int(), r.int()
		}
	case 6:
		m.Palettes = make([][]color.NRGBA, r.count(4))
		for i := range m.Palettes {
			m.Palettes[i] = r.palette()
		}
	default:
		return nil, fmt.Errorf("npk: unsupported IMG version %d", version)
	}

	for i := range m.frames {
		if err := m.readFrame(r, &m.frames[i]); err != nil {
			return nil, fmt.Errorf("npk: frame %d: %w", i, err)
		}
	}

	for i := range m.textures {
		m.textures[i].data = r.payload(m.textures[i].length)
	}
	if version != 1 {
		for i := range m.frames {
			if f := &m.frames[i]; f.format != FormatLink && f.atlas == nil {
				f.data = r.payload(f.length)
			}
		}
	}
	return m, r.err
}

func (m *IMG) readFrame(r *imgReader, f *imgFrame) error {
	f.link = -1
	f.format = ColorFormat(r.int32())
	if r.err != nil {
		return r.err
	}
	if !f.format.valid() {
		return fmt.Errorf("npk: unknown color format %s (encrypted IMG?)", f.format)
	}
	if f.format == FormatLink {
		f.link = r.int()
		return r.err
	}
	f.compress = r.int32()
	f.width, f.height = r.int(), r.int()
	f.length = r.int()
	f.x, f.y = r.int(), r.int()
	f.canvasW, f.canvasH = r.int(), r.int()
	if r.err != nil {
		return r.err
	}
	if m.Version == 5 && (f.format > FormatLink || f.length == 0) {
		r.int()
		a := &atlasRect{texture: r.int()}
		a.left, a.top = r.int(), r.int()
		a.right, a.bottom = r.int(), r.int()
		a.rotated = r.int() != 0
		f.atlas = a
		return r.err
	}

	if f.compress == compressNone && m.Version != 5 {
		if err := checkDimensions(f.width, f.height); err != nil {
			return err
		}
		f.length = f.width * f.height * f.format.bytesPerPixel()
	}
	if f.length < 0 {
		return fmt.Errorf("npk: negative data length %d", f.length)
	}
	if m.Version == 1 {
		f.data = r.payload(f.length)
	}
	return r.err
}

func (m *IMG) FrameCount() int { return len(m.frames) }

func (m *IMG) resolve(index int) (int, error) {
	if index < 0 || index >= len(m.frames) {
		return 0, fmt.Errorf("%w: %d of %d", ErrFrameIndex, index, len(m.frames))
	}
	cur := index
	for range m.frames {
		f := &m.frames[cur]
		if f.format != FormatLink {
			return cur, nil
		}
		if f.link < 0 || f.link >= len(m.frames) {
			return 0, fmt.Errorf("%w: frame %d points to %d of %d", ErrLink, cur, f.link, len(m.frames))
		}
		cur = f.link
	}
	return 0, fmt.Errorf("%w: frame %d is part of a cycle", ErrLink, index)
}

func (m *IMG) Frame(index int) (FrameInfo, error) {
	info := FrameInfo{Index: index, LinkTarget: -1}
	if index >= 0 && index < len(m.frames) && m.frames[index].format == FormatLink {
		info.IsLink, info.LinkTarget, info.ColorFormat = true, m.frames[index].link, FormatLink
	}
	target, err := m.resolve(index)
	if err != nil {
		return info, err
	}
	f := &m.frames[target]
	info.Width, info.Height = f.width, f.height
	info.X, info.Y = f.x, f.y
	info.CanvasWidth, info.CanvasHeight = f.canvasW, f.canvasH
	info.ColorFormat = f.format
	return info, nil
}

func (m *IMG) DecodeFrame(index, paletteIndex int) (*image.NRGBA, FrameInfo, error) {
	info, err := m.Frame(index)
	if err != nil {
		return nil, info, err
	}
	target, err := m.resolve(index)
	if err != nil {
		return nil, info, err
	}
	img, err := m.decodePixels(&m.frames[target], paletteIndex)
	if err != nil {
		return nil, info, fmt.Errorf("npk: frame %d: %w", index, err)
	}
	return img, info, nil
}

func (m *IMG) decodePixels(f *imgFrame, paletteIndex int) (*image.NRGBA, error) {
	if f.width == 0 || f.height == 0 {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1)), nil
	}
	if f.atlas != nil {
		return m.decodeAtlas(f.atlas)
	}
	if err := checkDimensions(f.width, f.height); err != nil {
		return nil, err
	}
	if f.format > FormatLink {
		return nil, fmt.Errorf("npk: %s frame without texture in IMG v%d", f.format, m.Version)
	}
	area := f.width * f.height
	if f.compress == compressNone {
		if area == 1 && len(f.data) < f.format.bytesPerPixel() {

			return image.NewNRGBA(image.Rect(0, 0, 1, 1)), nil
		}
		return decodeRaw(f.data, f.width, f.height, f.format)
	}
	if (m.Version == 4 || m.Version == 6) && f.format == FormatARGB1555 {
		if paletteIndex < 0 || paletteIndex >= max(1, len(m.Palettes)) {
			return nil, fmt.Errorf("%w: %d of %d", ErrPaletteIndex, paletteIndex, len(m.Palettes))
		}
		if len(m.Palettes) > 0 && len(m.Palettes[paletteIndex]) > 0 {
			indices, err := inflate(f.data, area)
			if err != nil {
				return nil, err
			}
			return decodeIndexed(indices, f.width, f.height, m.Palettes[paletteIndex]), nil
		}
	}
	raw, err := inflate(f.data, area*f.format.bytesPerPixel())
	if err != nil {
		return nil, err
	}
	return decodeRaw(raw, f.width, f.height, f.format)
}

func (m *IMG) decodeAtlas(a *atlasRect) (*image.NRGBA, error) {
	sheet, err := m.textureSheet(a.texture)
	if err != nil {
		return nil, err
	}
	rect := image.Rectangle{Min: image.Pt(a.left, a.top), Max: image.Pt(a.right, a.bottom)}
	if rect.Empty() || !rect.In(sheet.Rect) {
		return nil, fmt.Errorf("npk: rectangle %v outside texture %d %v", rect, a.texture, sheet.Rect)
	}
	w, h := rect.Dx(), rect.Dy()
	if !a.rotated {
		dst := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			copy(dst.Pix[y*dst.Stride:][:w*4], sheet.Pix[sheet.PixOffset(rect.Min.X, rect.Min.Y+y):])
		}
		return dst, nil
	}

	dst := image.NewNRGBA(image.Rect(0, 0, h, w))
	for y := range w {
		for x := range h {
			src := sheet.PixOffset(rect.Max.X-1-y, rect.Min.Y+x)
			copy(dst.Pix[y*dst.Stride+x*4:][:4], sheet.Pix[src:src+4])
		}
	}
	return dst, nil
}

func (m *IMG) textureSheet(index int) (*image.NRGBA, error) {
	if index < 0 || index >= len(m.textures) {
		return nil, fmt.Errorf("npk: texture %d of %d does not exist", index, len(m.textures))
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sheet != nil && m.sheetIndex == index {
		return m.sheet, nil
	}
	sheet, err := m.textures[index].decode()
	if err != nil {
		return nil, fmt.Errorf("npk: texture %d: %w", index, err)
	}
	m.sheet, m.sheetIndex = sheet, index
	return sheet, nil
}

func (t *imgTexture) decode() (*image.NRGBA, error) {
	if t.fullLength <= 0 || t.fullLength > ddsHeaderSize+maxTexturePixels*4 {
		return nil, fmt.Errorf("npk: invalid texture size %d", t.fullLength)
	}
	raw, err := inflate(t.data, t.fullLength)
	if err != nil {
		return nil, err
	}
	if t.format > FormatLink || bytes.HasPrefix(raw, []byte(ddsMagic)) {
		return DecodeDDS(raw)
	}
	if !t.format.valid() && len(bytes.Trim(raw, "\x00")) == 0 {
		// Later clients tag fully blank sheets with format 0x0C.
		if err := checkDimensions(t.width, t.height); err != nil {
			return nil, err
		}
		return image.NewNRGBA(image.Rect(0, 0, t.width, t.height)), nil
	}
	return decodeRaw(raw, t.width, t.height, t.format)
}

func DecodeFrame(imgData []byte, frameIndex int, paletteIndex int) (*image.NRGBA, FrameInfo, error) {
	m, err := ParseIMG(imgData)
	if err != nil {
		return nil, FrameInfo{Index: frameIndex, LinkTarget: -1}, err
	}
	return m.DecodeFrame(frameIndex, paletteIndex)
}

func EncodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func checkDimensions(w, h int) error {
	if w < 0 || h < 0 || w > maxTextureSide || h > maxTextureSide || w*h > maxTexturePixels {
		return fmt.Errorf("npk: invalid dimensions %dx%d", w, h)
	}
	return nil
}

func inflate(data []byte, size int) ([]byte, error) {
	zr, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	out := make([]byte, size)
	if n, err := io.ReadFull(zr, out); err != nil {
		return nil, fmt.Errorf("npk: inflated %d of %d bytes: %w", n, size, err)
	}
	return out, nil
}

func decodeIndexed(indices []byte, w, h int, palette []color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i, idx := range indices[:w*h] {

		c := palette[int(idx)%len(palette)]
		p := img.Pix[i*4:][:4]
		p[0], p[1], p[2], p[3] = c.R, c.G, c.B, c.A
	}
	return img
}

func decodeRaw(data []byte, w, h int, format ColorFormat) (*image.NRGBA, error) {
	if err := checkDimensions(w, h); err != nil {
		return nil, err
	}
	area := w * h
	if len(data) < area*format.bytesPerPixel() {
		return nil, errIMGTruncated
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	pix := img.Pix
	switch format {
	case FormatARGB8888:
		for i := 0; i < area*4; i += 4 {
			pix[i], pix[i+1], pix[i+2], pix[i+3] = data[i+2], data[i+1], data[i], data[i+3]
		}
	case FormatARGB4444:
		for i := range area {
			lo, hi := data[i*2], data[i*2+1]
			p := pix[i*4:][:4]
			p[0], p[1], p[2], p[3] = hi&0xF*17, lo>>4*17, lo&0xF*17, hi>>4*17
		}
	case FormatARGB1555:
		for i := range area {
			v := binary.LittleEndian.Uint16(data[i*2:])
			r, g, b := byte(v>>10&0x1F), byte(v>>5&0x1F), byte(v&0x1F)
			p := pix[i*4:][:4]
			p[0], p[1], p[2], p[3] = r<<3|r>>2, g<<3|g>>2, b<<3|b>>2, byte(v>>15)*0xFF
		}
	default:
		return nil, fmt.Errorf("npk: unsupported pixel format %s", format)
	}
	return img, nil
}
