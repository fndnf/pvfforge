package npk

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"pvfforge/internal/domain"
	"pvfforge/internal/index"
	"pvfforge/internal/pvf"
)

func le32(vals ...int) []byte {
	var b []byte
	for _, v := range vals {
		b = binary.LittleEndian.AppendUint32(b, uint32(int32(v)))
	}
	return b
}

func le16(vals ...uint16) []byte {
	var b []byte
	for _, v := range vals {
		b = binary.LittleEndian.AppendUint16(b, v)
	}
	return b
}

func deflate(b []byte) []byte {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	w.Write(b)
	w.Close()
	return buf.Bytes()
}

type testFile struct {
	name string
	data []byte
}

func buildNPK(files ...testFile) []byte {
	table := append([]byte(npkMagic), le32(len(files))...)
	offset := npkHeaderSize + len(files)*npkEntrySize + npkChecksumSize
	var body []byte
	for _, f := range files {
		table = append(table, le32(offset+len(body), len(f.data))...)
		name := npkNameKey
		for i := range len(f.name) {
			name[i] ^= f.name[i]
		}
		table = append(table, name[:]...)
		body = append(body, f.data...)
	}
	sum := npkChecksum(table)
	return slices.Concat(table, sum[:], body)
}

func writeNPK(t *testing.T, dir, name string, files ...testFile) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, buildNPK(files...), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

type testFrame struct {
	format   ColorFormat
	compress int32
	w, h     int
	data     []byte
	link     int
	extra    []byte
}

func (f testFrame) record() []byte {
	if f.format == FormatLink {
		return le32(int(f.format), f.link)
	}
	b := le32(int(f.format), int(f.compress), f.w, f.h, len(f.data), 3, 4, 50, 60)
	return append(b, f.extra...)
}

func buildIMG(version int, prelude, sheets []byte, frames ...testFrame) []byte {
	var idx, body []byte
	for _, f := range frames {
		idx = append(idx, f.record()...)
		if f.format != FormatLink {
			body = append(body, f.data...)
		}
	}
	return slices.Concat([]byte(imgMagic), le32(len(idx), 0, version, len(frames)), prelude, idx, sheets, body)
}

func buildDDS(fourCC string, w, h int, blocks []byte) []byte {
	b := make([]byte, ddsHeaderSize)
	copy(b, ddsMagic)
	copy(b[4:], le32(124, 0x1007, h, w))
	copy(b[76:], le32(32, 4))
	copy(b[84:], fourCC)
	return append(b, blocks...)
}

func wantPixels(t *testing.T, img *image.NRGBA, w, h int, want ...color.NRGBA) {
	t.Helper()
	if img.Rect != image.Rect(0, 0, w, h) {
		t.Fatalf("bounds = %v, want %dx%d", img.Rect, w, h)
	}
	for i, c := range want {
		if got := img.NRGBAAt(i%w, i/w); got != c {
			t.Errorf("pixel (%d,%d) = %v, want %v", i%w, i/w, got, c)
		}
	}
}

func mustDecode(t *testing.T, data []byte, frame, palette int) (*image.NRGBA, FrameInfo) {
	t.Helper()
	img, info, err := DecodeFrame(data, frame, palette)
	if err != nil {
		t.Fatalf("decode frame %d: %v", frame, err)
	}
	return img, info
}

var (
	red    = color.NRGBA{255, 0, 0, 255}
	green  = color.NRGBA{0, 255, 0, 255}
	blue   = color.NRGBA{0, 0, 255, 255}
	white  = color.NRGBA{255, 255, 255, 255}
	clearC = color.NRGBA{}
)

func TestReadNPKIndex(t *testing.T) {
	dir := t.TempDir()
	long := "sprite/character/fighter/atequipment/avatar/coat/fm_coat0000a.img"
	p := writeNPK(t, dir, "a.NPK",
		testFile{long, []byte("first")},
		testFile{"\xc5\xae\xb8\xf1\xb6\xb7", []byte("second")})

	entries, err := ReadNPKIndex(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Name != long || entries[1].Name != "女格斗" || entries[1].Index != 1 {
		t.Fatalf("entries = %+v", entries)
	}
	for i, want := range []string{"first", "second"} {
		if got, err := ReadNPKEntryData(entries[i]); err != nil || string(got) != want {
			t.Errorf("entry %d = %q, %v; want %q", i, got, err, want)
		}
	}
	if err := VerifyNPKHeader(p); err != nil {
		t.Errorf("VerifyNPKHeader: %v", err)
	}
}

func TestDecodeNPKNameKnownBytes(t *testing.T) {
	raw := make([]byte, npkNameSize)
	copy(raw, "\x03\x05\x11\x01\x1d\x0e\x40")
	copy(raw[7:], "n")
	if got := decodeNPKName(raw); got != "sprite/" {
		t.Fatalf("name = %q", got)
	}
	if npkNameKey[36] != 'D' || npkNameKey[37] != 'N' || npkNameKey[254] != 'F' || npkNameKey[255] != 0 {
		t.Fatalf("unexpected key padding % x", npkNameKey[36:])
	}
}

func TestNPKTolerance(t *testing.T) {
	dir := t.TempDir()
	good := buildNPK(testFile{"sprite/a.img", []byte("payload")})
	write := func(name string, b []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}

	badSum := slices.Clone(good)
	badSum[npkHeaderSize+npkEntrySize] ^= 0xFF
	p := write("badsum.npk", badSum)
	entries, err := ReadNPKIndex(p)
	if err != nil || len(entries) != 1 {
		t.Fatalf("bad checksum must stay readable: %v", err)
	}
	if err := VerifyNPKHeader(p); !errors.Is(err, ErrChecksum) {
		t.Errorf("VerifyNPKHeader = %v, want ErrChecksum", err)
	}

	entries, err = ReadNPKIndex(write("cut.npk", good[:len(good)-3]))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := ReadNPKEntryData(entries[0]); err != nil || string(got) != "payl" {
		t.Errorf("overrunning entry = %q, %v", got, err)
	}
	entries[0].Offset = 1 << 20
	if _, err := ReadNPKEntryData(entries[0]); err == nil {
		t.Error("offset outside the file must fail")
	}

	for name, b := range map[string][]byte{"empty.npk": nil, "text.npk": bytes.Repeat([]byte("x"), 64)} {
		if _, err := ReadNPKIndex(write(name, b)); !errors.Is(err, ErrNotNPK) {
			t.Errorf("%s: err = %v, want ErrNotNPK", name, err)
		}
	}
	if _, err := ReadNPKIndex(write("count.npk", append([]byte(npkMagic), le32(1<<30)...))); err == nil {
		t.Error("oversized entry count must fail")
	}
}

func TestIMGv2Formats(t *testing.T) {
	argb8888 := []byte{0, 0, 255, 255, 1, 2, 3, 4}
	img := buildIMG(2, nil, nil,
		testFrame{format: FormatARGB8888, compress: 6, w: 2, h: 1, data: deflate(argb8888)},
		testFrame{format: FormatARGB8888, compress: 5, w: 2, h: 1, data: argb8888},
		testFrame{format: FormatARGB4444, compress: 6, w: 2, h: 1, data: deflate(le16(0xF0F0, 0x8421))},
		testFrame{format: FormatARGB1555, compress: 6, w: 2, h: 2, data: deflate(le16(0xFC00, 0x83E0, 0x801F, 0x7FFF))},
	)
	argbWant := []color.NRGBA{red, {3, 2, 1, 4}}
	for i := range 2 {
		got, info := mustDecode(t, img, i, 0)
		wantPixels(t, got, 2, 1, argbWant...)
		want := FrameInfo{Index: i, Width: 2, Height: 1, X: 3, Y: 4, CanvasWidth: 50, CanvasHeight: 60, LinkTarget: -1, ColorFormat: FormatARGB8888}
		if info != want {
			t.Errorf("info = %+v, want %+v", info, want)
		}
	}
	got, _ := mustDecode(t, img, 2, 0)
	wantPixels(t, got, 2, 1, green, color.NRGBA{0x44, 0x22, 0x11, 0x88})
	got, _ = mustDecode(t, img, 3, 0)
	wantPixels(t, got, 2, 2, red, green, blue, color.NRGBA{255, 255, 255, 0})
}

func TestIMGv1InlinePayload(t *testing.T) {
	first, link, last := testFrame{format: FormatARGB1555, compress: 5, w: 1, h: 1, data: le16(0xFC00)},
		testFrame{format: FormatLink, link: 2},
		testFrame{format: FormatARGB8888, compress: 6, w: 1, h: 1, data: deflate([]byte{255, 0, 0, 255})}
	data := slices.Concat([]byte(imgMagicV1), make([]byte, 6), le32(1, 3),
		first.record(), first.data, link.record(), last.record(), last.data)
	got, _ := mustDecode(t, data, 0, 0)
	wantPixels(t, got, 1, 1, red)
	got, _ = mustDecode(t, data, 1, 0)
	wantPixels(t, got, 1, 1, blue)
}

func TestIMGPalettes(t *testing.T) {
	frame := testFrame{format: FormatARGB1555, compress: 6, w: 3, h: 1, data: deflate([]byte{0, 1, 3})}
	palA := []byte{255, 0, 0, 255, 0, 255, 0, 255}
	palB := []byte{0, 0, 255, 255, 255, 255, 255, 255}

	v4 := buildIMG(4, append(le32(2), palA...), nil, frame,
		testFrame{format: FormatARGB1555, compress: 5, w: 1, h: 1, data: le16(0x801F)})
	got, _ := mustDecode(t, v4, 0, 0)
	wantPixels(t, got, 3, 1, red, green, green)
	got, _ = mustDecode(t, v4, 1, 0)
	wantPixels(t, got, 1, 1, blue)

	v6 := buildIMG(6, slices.Concat(le32(2), le32(2), palA, le32(2), palB), nil, frame)
	got, _ = mustDecode(t, v6, 0, 0)
	wantPixels(t, got, 3, 1, red, green, green)
	got, _ = mustDecode(t, v6, 0, 1)
	wantPixels(t, got, 3, 1, blue, white, white)
	for _, p := range []int{-1, 2} {
		if _, _, err := DecodeFrame(v6, 0, p); !errors.Is(err, ErrPaletteIndex) {
			t.Errorf("palette %d: err = %v, want ErrPaletteIndex", p, err)
		}
	}
}

func TestIMGLinks(t *testing.T) {
	data := buildIMG(2, nil, nil,
		testFrame{format: FormatLink, link: 1},
		testFrame{format: FormatLink, link: 2},
		testFrame{format: FormatARGB1555, compress: 5, w: 1, h: 1, data: le16(0xFC00)},
		testFrame{format: FormatLink, link: 4},
		testFrame{format: FormatLink, link: 3},
		testFrame{format: FormatLink, link: 5},
		testFrame{format: FormatLink, link: 99},
		testFrame{format: FormatLink, link: -1},
	)
	got, info := mustDecode(t, data, 0, 0)
	wantPixels(t, got, 1, 1, red)
	if !info.IsLink || info.LinkTarget != 1 || info.Index != 0 || info.Width != 1 || info.ColorFormat != FormatARGB1555 {
		t.Errorf("link info = %+v", info)
	}
	for i := 3; i < 8; i++ {
		if _, info, err := DecodeFrame(data, i, 0); !errors.Is(err, ErrLink) || !info.IsLink {
			t.Errorf("frame %d: err = %v, info = %+v; want ErrLink", i, err, info)
		}
	}
	for _, i := range []int{-1, 8} {
		if _, _, err := DecodeFrame(data, i, 0); !errors.Is(err, ErrFrameIndex) {
			t.Errorf("frame %d: err = %v, want ErrFrameIndex", i, err)
		}
	}
}

func TestIMGBlankFrames(t *testing.T) {
	data := buildIMG(2, nil, nil,
		testFrame{format: FormatARGB8888, compress: 6, w: 0, h: 0, data: deflate(nil)},
		testFrame{format: FormatARGB1555, compress: 5, w: 1, h: 1})
	for i := range 2 {
		got, _ := mustDecode(t, data, i, 0)
		wantPixels(t, got, 1, 1, clearC)
	}
}

func TestIMGv5Atlas(t *testing.T) {
	const (
		cRed   = 0xF800
		cGreen = 0x07E0
	)

	dxt1 := slices.Concat(le16(cRed, 0), le32(0), le16(cRed, cGreen), []byte{0x55, 0, 0, 0})
	dds := buildDDS(fourCCDXT1, 8, 4, dxt1)
	raw := le16(0x801F, 0xFC00)
	blank := make([]byte, 2)
	sheets := [][]byte{deflate(dds), deflate(raw), deflate(blank)}

	texture := func(format, i, full, w, h int) []byte {
		return le32(1, format, i, len(sheets[i]), full, w, h)
	}
	prelude := slices.Concat(le32(3, 0), le32(0),
		texture(int(FormatDXT1), 0, len(dds), 8, 4),
		texture(int(FormatARGB1555), 1, len(raw), 2, 1),
		texture(0x0C, 2, len(blank), 1, 1))
	atlas := func(tex, l, t, r, b, rot int) []byte { return le32(0, tex, l, t, r, b, rot) }

	data := buildIMG(5, prelude, slices.Concat(sheets...),
		testFrame{format: FormatDXT1, compress: 7, w: 2, h: 2, extra: atlas(0, 3, 0, 5, 2, 0)},
		testFrame{format: FormatDXT1, compress: 7, w: 2, h: 3, extra: atlas(0, 3, 0, 6, 2, 1)},
		testFrame{format: FormatARGB1555, compress: 7, w: 1, h: 1, extra: atlas(1, 1, 0, 2, 1, 0)},
		testFrame{format: FormatARGB1555, compress: 6, w: 1, h: 1, data: deflate(le16(0x83E0))},
		testFrame{format: FormatARGB8888, compress: 7, w: 1, h: 1, extra: atlas(2, 0, 0, 1, 1, 0)},
		testFrame{format: FormatDXT1, compress: 7, w: 9, h: 9, extra: atlas(0, 0, 0, 9, 9, 0)},
		testFrame{format: FormatDXT1, compress: 7, w: 1, h: 1, extra: atlas(7, 0, 0, 1, 1, 0)},
	)
	got, _ := mustDecode(t, data, 0, 0)
	wantPixels(t, got, 2, 2, red, green, red, red)
	got, _ = mustDecode(t, data, 1, 0)
	wantPixels(t, got, 2, 3, green, red, green, red, red, red)
	got, _ = mustDecode(t, data, 2, 0)
	wantPixels(t, got, 1, 1, red)
	got, _ = mustDecode(t, data, 3, 0)
	wantPixels(t, got, 1, 1, green)
	got, _ = mustDecode(t, data, 4, 0)
	wantPixels(t, got, 1, 1, clearC)
	for _, i := range []int{5, 6} {
		if _, _, err := DecodeFrame(data, i, 0); err == nil {
			t.Errorf("frame %d: expected an error", i)
		}
	}
}

func TestIMGMalformed(t *testing.T) {
	if _, err := ParseIMG([]byte("nope")); !errors.Is(err, ErrNotIMG) {
		t.Errorf("err = %v, want ErrNotIMG", err)
	}
	if _, err := ParseIMG(buildIMG(9, nil, nil)); err == nil {
		t.Error("unknown version must fail")
	}
	if _, err := ParseIMG(buildIMG(2, nil, nil, testFrame{format: 0x42})); err == nil {
		t.Error("unknown color format must fail")
	}
	huge := buildIMG(2, nil, nil, testFrame{format: FormatARGB8888, compress: 6, w: 1 << 30, h: 1 << 30, data: deflate(nil)})
	if _, _, err := DecodeFrame(huge, 0, 0); err == nil {
		t.Error("huge dimensions must fail")
	}

	pal := append(le32(1), 1, 2, 3, 4)
	for _, sample := range [][]byte{
		buildIMG(2, nil, nil, testFrame{format: FormatARGB8888, compress: 6, w: 1, h: 1, data: deflate(make([]byte, 4))}),
		buildIMG(4, pal, nil, testFrame{format: FormatARGB1555, compress: 6, w: 1, h: 1, data: deflate([]byte{0})}),
		buildIMG(5, slices.Concat(le32(1, 0), pal, le32(1, 18, 0, 0, 136, 4, 4)), nil,
			testFrame{format: FormatDXT1, compress: 7, w: 4, h: 4, extra: le32(0, 0, 0, 0, 4, 4, 0)}),
		buildIMG(6, append(le32(1), pal...), nil, testFrame{format: FormatARGB1555, compress: 6, w: 1, h: 1, data: deflate([]byte{0})}),
	} {
		for n := range sample {
			DecodeFrame(sample[:n], 0, 0)
		}
		for i := 16; i < len(sample); i++ {
			for _, v := range []byte{0x7F, 0x80, 0xFF} {
				mut := slices.Clone(sample)
				mut[i] = v
				DecodeFrame(mut, 0, 0)
			}
		}
	}
}

func TestDXT1(t *testing.T) {

	img, err := DecodeDDS(buildDDS(fourCCDXT1, 4, 4, slices.Concat(le16(0xF800, 0x001F), le32(0b11_10_01_00))))
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, img, 4, 4, red, blue, color.NRGBA{170, 0, 85, 255}, color.NRGBA{85, 0, 170, 255}, red)

	img, err = DecodeDDS(buildDDS(fourCCDXT1, 3, 2, slices.Concat(le16(0x001F, 0xF800), le32(0b11_11_10_01))))
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, img, 3, 2, red, color.NRGBA{127, 0, 127, 255}, clearC, blue, blue, blue)
}

func TestDXT3(t *testing.T) {
	block := slices.Concat(le32(0x000F_8000|0x0, 0), le16(0x001F, 0xF800), le32(0))
	img, err := DecodeDDS(buildDDS(fourCCDXT3, 4, 4, block))
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, img, 4, 4, color.NRGBA{0, 0, 255, 0}, color.NRGBA{0, 0, 255, 0}, color.NRGBA{0, 0, 255, 0},
		color.NRGBA{0, 0, 255, 0x88}, blue)
}

func TestDXT5(t *testing.T) {
	alphaBits := func(idx ...uint64) []byte {
		var v uint64
		for i, x := range idx {
			v |= x << (3 * i)
		}
		return binary.LittleEndian.AppendUint64(nil, v)[:6]
	}
	at := func(a byte) color.NRGBA { return color.NRGBA{255, 0, 0, a} }

	block := slices.Concat([]byte{210, 0}, alphaBits(0, 1, 2, 7), le16(0xF800, 0), le32(0))
	img, err := DecodeDDS(buildDDS(fourCCDXT5, 4, 4, block))
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, img, 4, 4, at(210), at(0), at(180), at(30), at(210))

	block = slices.Concat([]byte{0, 100}, alphaBits(1, 2, 5, 6, 7), le16(0xF800, 0), le32(0))
	img, err = DecodeDDS(buildDDS(fourCCDXT5, 4, 4, block))
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, img, 4, 4, at(100), at(20), at(80), at(0), at(255))

	if _, err := DecodeDDS(buildDDS(fourCCDXT5, 8, 4, block)); err == nil {
		t.Error("missing blocks must fail")
	}
	if _, err := DecodeDDS(buildDDS("DX10", 4, 4, block)); err == nil {
		t.Error("unsupported FourCC must fail")
	}
}

func solidIMG(c uint16) []byte {
	return buildIMG(2, nil, nil,
		testFrame{format: FormatARGB1555, compress: 5, w: 1, h: 1, data: le16(c)},
		testFrame{format: FormatLink, link: 0})
}

func TestPackSet(t *testing.T) {
	dir := t.TempDir()
	const cRed, cBlue = 0xFC00, 0x801F
	writeNPK(t, dir, "sprite_item.NPK",
		testFile{"sprite/item/iconarmor.img", solidIMG(cBlue)},
		testFile{"sprite/Item/Common/coat.img", solidIMG(cBlue)},
		testFile{"sprite/item/weapon/a.img", solidIMG(cRed)})
	writeNPK(t, dir, "!patch.npk",
		testFile{"sprite/item/iconarmor.img", solidIMG(cRed)},
		testFile{"sprite/item/iconarmor.img", solidIMG(cBlue)},
		testFile{"sprite/item/common/coat.img", []byte("encrypted garbage that must not shadow the original")},
		testFile{"--- patch by nobody ---", nil})
	for name, b := range map[string]string{"broken.npk": "junk", "readme.txt": "x"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(b), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	s, err := OpenPackSet(dir)
	if err != nil {
		t.Fatal(err)
	}
	if npks, imgs := s.Count(); npks != 2 || imgs != 3 {
		t.Errorf("Count = %d, %d; want 2, 3", npks, imgs)
	}
	if w := s.Warnings(); len(w) != 1 || !errors.Is(w[0], ErrNotNPK) {
		t.Errorf("Warnings = %v", w)
	}

	for _, p := range []string{"Item/IconArmor.img", `item\iconarmor.img`, "/Sprite/Item//IconArmor.IMG", " sprite/item/iconarmor.img "} {
		img, info, err := s.GetIcon(p, 1)
		if err != nil {
			t.Errorf("GetIcon(%q): %v", p, err)
			continue
		}
		wantPixels(t, img, 1, 1, red)
		if !info.IsLink {
			t.Errorf("GetIcon(%q) info = %+v", p, info)
		}
	}
	img, _, err := s.GetIcon("item/common/coat.img", 0)
	if err != nil {
		t.Fatal(err)
	}
	wantPixels(t, img, 1, 1, blue)

	if s.HasImage("item/missing.img") || !s.HasImage("Item/Weapon/A.img") {
		t.Error("HasImage gives wrong answers")
	}
	if _, _, err := s.GetIcon("item/missing.img", 0); !errors.Is(err, ErrImageNotFound) {
		t.Errorf("missing icon err = %v", err)
	}
	if _, _, err := s.GetIcon("item/iconarmor.img", 7); !errors.Is(err, ErrFrameIndex) {
		t.Errorf("bad frame err = %v", err)
	}
	if raw, err := s.ReadIMG("Item/IconArmor.img"); err != nil || !bytes.Equal(raw, solidIMG(cRed)) {
		t.Errorf("ReadIMG = %d bytes, %v", len(raw), err)
	}

	data, _, err := s.GetIconPNG("item/iconarmor.img", 0)
	if err != nil {
		t.Fatal(err)
	}
	if dec, err := png.Decode(bytes.NewReader(data)); err != nil || color.NRGBAModel.Convert(dec.At(0, 0)) != red {
		t.Errorf("PNG round trip failed: %v", err)
	}

	all := []string{"sprite/item/common/coat.img", "sprite/item/iconarmor.img", "sprite/item/weapon/a.img"}
	for _, tc := range []struct {
		prefix string
		limit  int
		want   []string
	}{
		{"", 0, all}, {"spr", 2, all[:2]}, {"sprite/item", 0, all},
		{"Item/Icon", 10, all[1:2]}, {`item\weapon\`, 10, all[2:]}, {"zzz", 10, nil},
	} {
		if got := s.ListImages(tc.prefix, tc.limit); !slices.Equal(got, tc.want) {
			t.Errorf("ListImages(%q, %d) = %v, want %v", tc.prefix, tc.limit, got, tc.want)
		}
	}

	if _, err := OpenPackSet(filepath.Join(dir, "nope")); err == nil {
		t.Error("missing directory must fail")
	}
}

func TestPackSetCacheConcurrent(t *testing.T) {
	dir := t.TempDir()
	frames := make([]testFrame, 40)
	for i := range frames {
		frames[i] = testFrame{format: FormatARGB8888, compress: 5, w: 1, h: 1, data: []byte{0, 0, byte(i), 255}}
	}
	writeNPK(t, dir, "a.npk", testFile{"sprite/a.img", buildIMG(2, nil, nil, frames...)})
	s, err := OpenPackSet(dir)
	if err != nil {
		t.Fatal(err)
	}
	a, _, _ := s.GetIcon("a.img", 1)
	if b, _, _ := s.GetIcon("a.img", 1); a == nil || a != b {
		t.Error("second GetIcon must return the cached image")
	}
	s.SetFrameCacheSize(8)
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for n := range 400 {
				i := (n*7 + g) % len(frames)
				img, _, err := s.GetIcon("a.img", i)
				if err != nil || img.Pix[0] != byte(i) {
					t.Errorf("frame %d: %v", i, err)
					return
				}
			}
		})
	}
	wg.Wait()
	if n := s.frames.len(); n != 8 {
		t.Errorf("frame cache holds %d entries, want 8", n)
	}
}

func TestLRU(t *testing.T) {
	c := newLRU[string, int](3, 100)
	c.getOrAdd("a", 1, 10)
	c.getOrAdd("b", 2, 10)
	c.getOrAdd("c", 3, 10)
	c.get("a")
	c.getOrAdd("d", 4, 10)
	if _, ok := c.get("b"); ok {
		t.Error("b should be evicted")
	}
	if v := c.getOrAdd("a", 9, 10); v != 1 {
		t.Errorf("getOrAdd returned %d, want the existing 1", v)
	}
	c.getOrAdd("big", 5, 500)
	if _, ok := c.get("big"); !ok || c.len() != 1 {
		t.Errorf("len = %d", c.len())
	}
	c.remove("big")
	if c.len() != 0 || c.cost != 0 {
		t.Errorf("len = %d, cost = %d", c.len(), c.cost)
	}
}

func openClient(t *testing.T) *PackSet {
	t.Helper()
	dir := os.Getenv("PVFFORGE_TEST_CLIENT_DIR")
	if dir == "" {
		t.Skip("PVFFORGE_TEST_CLIENT_DIR not set")
	}
	s, err := OpenPackSet(dir)
	if err != nil {
		t.Fatal(err)
	}
	npks, imgs := s.Count()
	t.Logf("%d NPK files, %d distinct images, %d warnings", npks, imgs, len(s.Warnings()))
	if npks == 0 || imgs == 0 {
		t.Fatal("no images indexed")
	}
	return s
}

func TestRealClientIcons(t *testing.T) {
	s := openClient(t)
	for _, tc := range []struct {
		path  string
		frame int
	}{
		{"Item/IconArmor.img", 21},
		{"Item/common/coat.img", 2},
		{"Item/IconWeapon.img", 0},
		{"Item/Weapon/Fighter/knuckle.img", 0},
		{"Item/Weapon/Gunner/revolver.img", 1},
		{"Item/stackable/consumption.img", 0},
		{"Item/IconStackable.img", 0},
	} {
		img, info, err := s.GetIcon(tc.path, tc.frame)
		if err != nil {
			t.Errorf("%s[%d]: %v", tc.path, tc.frame, err)
			continue
		}
		visible := 0
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] != 0 {
				visible++
			}
		}
		data, _, err := s.GetIconPNG(tc.path, tc.frame)
		if err != nil {
			t.Errorf("%s[%d]: PNG: %v", tc.path, tc.frame, err)
			continue
		}
		if dec, err := png.Decode(bytes.NewReader(data)); err != nil || dec.Bounds() != img.Bounds() {
			t.Errorf("%s[%d]: PNG round trip: %v", tc.path, tc.frame, err)
		}
		if visible == 0 || info.Width != 28 || info.Height != 28 {
			t.Errorf("%s[%d]: %d visible pixels, info %+v", tc.path, tc.frame, visible, info)
		}
		t.Logf("%s[%d]: %dx%d %s, %d visible pixels, PNG %d bytes", tc.path, tc.frame, info.Width, info.Height, info.ColorFormat, visible, len(data))
	}
}

func TestRealClientSample(t *testing.T) {
	s := openClient(t)
	var mu sync.Mutex
	stats := map[string]int{}
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range maxScanWorkers {
		wg.Go(func() {
			for i := range jobs {
				p := s.paths[i]
				data, err := ReadNPKEntryData(s.images[p])
				if err != nil {
					t.Errorf("%s: %v", p, err)
					continue
				}
				m, err := ParseIMG(data)
				if err != nil {
					t.Errorf("%s: %v", p, err)
					continue
				}
				for f := 0; f < m.FrameCount(); f += max(1, m.FrameCount()/4) {
					_, info, err := m.DecodeFrame(f, 0)
					if err != nil {
						t.Errorf("%s: %v", p, err)
						break
					}
					mu.Lock()
					stats["v"+string(rune('0'+m.Version))+" "+info.ColorFormat.String()]++
					mu.Unlock()
				}
			}
		})
	}
	for i, p := range s.paths {

		if i%20 == 0 || strings.Contains(p, "pr_coat21000") || strings.Contains(p, "metrocenter/") || strings.Contains(p, "damagefontskin/") {
			jobs <- i
		}
	}
	close(jobs)
	wg.Wait()
	t.Logf("decoded frames: %v", stats)
}

func TestRealPVFIcons(t *testing.T) {
	pvfPath := os.Getenv("PVFFORGE_TEST_PVF")
	if pvfPath == "" {
		t.Skip("PVFFORGE_TEST_PVF not set")
	}
	s := openClient(t)
	arc, err := pvf.Open(pvfPath, pvf.OpenOptions{Encoding: pvf.EncodingAuto})
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	idx, err := index.Build(arc, index.BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, cat := range []domain.Category{domain.CategoryEquipment, domain.CategoryStackable} {
		total, resolved := 0, 0
		for off := 0; ; off += 200 {
			items := idx.Search(index.SearchQuery{Category: cat, Offset: off, Limit: 200}).Items
			if len(items) == 0 {
				break
			}
			for _, it := range items {
				if it.IconPath == "" {
					continue
				}
				total++
				_, _, err := s.GetIcon(it.IconPath, it.IconIndex)
				switch {
				case err == nil:
					resolved++
				case !errors.Is(err, ErrImageNotFound) && !errors.Is(err, ErrFrameIndex):
					t.Errorf("%s: %v", it.Path, err)
				}
			}
		}
		t.Logf("%s: %d of %d icons resolved", cat, resolved, total)
		if total == 0 || resolved*100 < total*99 {
			t.Errorf("%s: only %d of %d icons resolved", cat, resolved, total)
		}
	}
}
