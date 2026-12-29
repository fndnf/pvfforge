package domain

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"
)

func le(values ...any) []byte {
	var b bytes.Buffer
	for _, v := range values {
		if s, ok := v.(string); ok {
			binary.Write(&b, binary.LittleEndian, int32(len(s)))
			b.WriteString(s)
			continue
		}
		binary.Write(&b, binary.LittleEndian, v)
	}
	return b.Bytes()
}

type (
	u8  = uint8
	u16 = uint16
	i16 = int16
	i32 = int32
	f32 = float32
)

func fullBinaryANI() []byte {
	return le(
		u16(2), u16(2), "Map/a.img", "sprite/b%04d.img",
		u16(5), u16(0), u8(1), u16(1), u8(1), u16(3), u16(2), u16(28), u16(4),
		u16(18), u8(1), i32(30), i32(200), u8(1), u8(2), u8(3), u8(4), u16(2),

		u16(2), u16(15), i32(1), i32(2), i32(3), i32(4), i32(5), i32(6), u16(14), i32(-1), i32(-2), i32(-3), i32(7), i32(8), i32(9),
		i16(1), u16(12), i32(-91), i32(-112),
		u16(18), u16(0), u8(1), u16(1), u8(0), u16(3), u16(1), u16(17), u16(7), f32(1.5), f32(0.5), u16(8), f32(90),
		u16(9), u8(255), u8(128), u8(0), u8(64), u16(10), u8(1), u16(11), u16(5), u8(10), u8(20), u8(30),
		u16(12), i32(1500), u16(13), u16(1), u16(16), "SOUND_1", u16(23), i32(7), u16(24), u16(3), u16(25), u16(26), i32(4),
		u16(27), i16(-1), i16(2), i16(3), i16(4), u16(12), i32(150),

		u16(0), i16(-1), i32(5), i32(6), u16(1), u16(11), u16(6), i16(3), i16(-4),
	)
}

func TestParseBinaryANI(t *testing.T) {
	raw := fullBinaryANI()
	if !IsBinaryANI(raw) {
		t.Fatal("not recognised as binary")
	}
	a, err := ParseANI(raw, nil, nil, pvf.EncodingTW)
	if err != nil {
		t.Fatal(err)
	}
	if !a.RawIsBinary || !a.Loop || !a.Shadow || a.Coord != 2 || a.Operation != 4 || a.FrameMax != 2 {
		t.Errorf("globals: %+v", a)
	}
	if want := (&ANISpectrum{1, 30, 200, [4]uint8{1, 2, 3, 4}, "LINEARDODGE"}); !reflect.DeepEqual(a.Spectrum, want) {
		t.Errorf("spectrum = %+v", a.Spectrum)
	}
	got := a.Frames[0]
	got.present = 0
	want := ANIFrame{
		ImagePath: "sprite/b%04d.img", ImageIndex: 12, PosX: -91, PosY: -112, DelayMs: 150,
		ScaleX: 1.5, ScaleY: 0.5, RotateDeg: 90, RGBA: [4]uint8{255, 128, 0, 64},
		GraphicEffect: "MONOCHROME", EffectArgs: []int32{10, 20, 30}, Interpolation: true,
		DamageBox: []ANIBox{{-1, -2, -3, 7, 8, 9}}, AttackBox: []ANIBox{{1, 2, 3, 4, 5, 6}},
		DamageType: "SUPERARMOR", FlipType: "ALL", PlaySound: "SOUND_1", SetFlag: 7, LoopStart: true, LoopEnd: 4,
		Clip: [4]int16{-1, 2, 3, 4}, Loop: 1, Coord: 1, Preload: true,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("frame 0:\n got %+v\nwant %+v", got, want)
	}
	if f := a.Frames[1]; f.ImagePath != "" || f.PosX != 5 || !reflect.DeepEqual(f.EffectArgs, []int32{3, -4}) || f.ScaleX != 1 {
		t.Errorf("frame 1: %+v", f)
	}
	if !reflect.DeepEqual(a.ImagePaths, []string{"sprite/b%04d.img"}) {
		t.Errorf("image paths: %v", a.ImagePaths)
	}
	assertANITextRoundTrip(t, "full", a)

	for n := range raw {
		if _, _, err := readBinaryANI(raw[:n], pvf.EncodingTW, aniQuirks{}); err == nil {
			t.Fatalf("no error for a file cut to %d bytes", n)
		}
	}
	if b, err := parseBinaryANI(append(bytes.Clone(raw), 0), pvf.EncodingTW); err != nil || len(b.Frames) != 2 {
		t.Errorf("trailing byte: %v", err)
	}

	raw = le(u16(3), u16(1), "a.img", u16(0),
		u16(0), i16(0), u16(155), i32(-5), i32(-6),
		u16(0), i16(0), u16(156), i32(-5), i32(-6), u16(1), u16(12), i32(80),
		u16(0), i16(0), u16(157), i32(-5), i32(-6))
	b, err := parseBinaryANI(raw, pvf.EncodingTW)
	c, cErr := parseBinaryANI(le(u16(1), u16(1), "a.img", u16(1), u16(3), u8(1),
		u16(0), i16(0), u16(155), i32(-5), i32(-6), u16(1), u16(12), i32(80)), pvf.EncodingTW)
	if cErr != nil || c.Coord != 1 || c.Frames[0].ImageIndex != 155 {
		t.Errorf("short coord: %+v, %v", c, cErr)
	}
	if err != nil || len(b.Frames) != 3 || b.Frames[1].DelayMs != 80 || b.Frames[2].ImageIndex != 157 {
		t.Errorf("omitted counts: %+v, %v", b, err)
	}
}

func assertANITextRoundTrip(t *testing.T, name string, a *ANIAnimation) {
	t.Helper()
	text := DecompileANI(a)
	b, err := ParseANI([]byte(text), nil, nil, pvf.EncodingUTF8)
	if err != nil {
		t.Errorf("%s: reparse: %v\n%s", name, err, text)
		return
	}
	b.RawIsBinary, b.textLoss = a.RawIsBinary, a.textLoss
	if !reflect.DeepEqual(a, b) {
		t.Errorf("%s: text round trip differs\n%s\n got %+v\nwant %+v", name, text, b, a)
	}
}

const textANI = "#PVF_File\r\n[LOOP]\r\n1\r\n[SHADOW]\r\n\t1\r\n[FRAME MAX]\r\n\t2\r\n\r\n[FRAME000]\r\n\t[IMAGE]\r\n\t\t`Npc/x.img`\t3\r\n" +
	"\t[IMAGE POS]\r\n\t\t-10\t-20\r\n\t[DELAY]\r\n\t\t80\r\n\t[DAMAGE BOX]\r\n\t\t-9\t-5\t0\t18\t10\t60\r\n" +
	"\r\n[FRAME001]\r\n\t[IMAGE]\r\n\t\t``\t0\r\n\t[IMAGE POS]\r\n\t\t1\t2\r\n\t[IMAGE RATE]\r\n\t\t2.0\t0.5\r\n\t[GRAPHIC EFFECT]\r\n\t\t`lineardodge`\r\n"

func TestParseScriptANI(t *testing.T) {
	st := pvf.NewStringTable(pvf.EncodingTW)
	compiled, errs := pvf.Compile(textANI, st, false)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	for name, raw := range map[string][]byte{"text": []byte(textANI), "bom": []byte("\ufeff" + textANI), "compiled": compiled} {
		if IsBinaryANI(raw) {
			t.Errorf("%s: recognised as binary", name)
		}
		a, err := ParseANI(raw, st, nil, pvf.EncodingUTF8)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		f := a.Frames
		if a.RawIsBinary || !a.Loop || !a.Shadow || a.FrameMax != 2 || f[0].ImagePath != "Npc/x.img" || f[0].ImageIndex != 3 ||
			f[0].PosY != -20 || f[0].DelayMs != 80 || len(f[0].DamageBox) != 1 || f[1].ScaleX != 2 || f[1].GraphicEffect != "LINEARDODGE" {
			t.Errorf("%s: %+v", name, a)
		}
		assertANITextRoundTrip(t, name, a)
	}
}

func TestParseANIRejectsOtherData(t *testing.T) {
	if a, err := ParseANI(nil, nil, nil, pvf.EncodingTW); err != nil || len(a.Frames) != 0 {
		t.Errorf("empty file: %v, %v", a, err)
	}
	for name, raw := range map[string][]byte{
		"text":   []byte("hello world, this is no animation"),
		"zeros":  make([]byte, 5),
		"random": {9, 200, 7, 90, 1, 1, 1, 1, 1, 1, 1, 1},
		"broken": []byte("[FRAME MAX]\n1\n[FRAME000]\n[IMAGE]\n`x"),
	} {
		if _, err := ParseANI(raw, nil, nil, pvf.EncodingTW); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, err := ParseANI([]byte{0xB0, 0xD0, 5, 0, 0, 0, 0}, nil, nil, pvf.EncodingTW); err == nil {
		t.Error("compiled script without a string table: no error")
	}
}

func TestResolveANIImagePath(t *testing.T) {
	for in, want := range map[string]string{
		"a/b.img": "a/b.img", "fm_body%04d.img": "fm_body0000.img", "f%02d%02dg.img": "f0000g.img", "x%d.img": "x0.img", "50%.img": "50%.img",
	} {
		if got := ResolveANIImagePath(in, nil); got != want {
			t.Errorf("%s -> %s, want %s", in, got, want)
		}
	}
}

func solid(w, h int, c color.NRGBA) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		copy(img.Pix[i:], []byte{c.R, c.G, c.B, c.A})
	}
	return img
}

func TestANITransform(t *testing.T) {
	area, err := frameRect(npk.FrameInfo{X: 10, Y: 20, Width: 4, Height: 6})
	if err != nil || area != image.Rect(10, 20, 14, 26) {
		t.Fatalf("frameRect: %v, %v", area, err)
	}
	if _, err := frameRect(struct{ X int }{}); err == nil {
		t.Error("frameRect accepted a struct without a size")
	}
	f := newANIFrame(0)
	f.PosX, f.PosY = -100, -200
	if got := f.transform(area.Min).bounds(4, 6); got != image.Rect(-90, -180, -86, -174) {
		t.Errorf("plain: %v", got)
	}
	f.ScaleX, f.ScaleY = 2, 0.5
	if got := f.transform(area.Min).bounds(4, 6); got != image.Rect(-180, -90, -172, -87) {
		t.Errorf("scaled: %v", got)
	}
	f.ScaleX, f.ScaleY, f.RotateDeg = 1, 1, 90
	if got := f.transform(area.Min).bounds(4, 6); got != image.Rect(174, -90, 180, -86) {
		t.Errorf("rotated: %v", got)
	}
}

func TestANIResampleAndRecolor(t *testing.T) {
	src := solid(4, 4, color.NRGBA{200, 100, 50, 255})
	src.SetNRGBA(0, 0, color.NRGBA{0, 0, 255, 255})
	f := newANIFrame(0)
	f.FlipType = "HORIZON"
	tr := f.transform(image.Point{})
	rect := tr.bounds(4, 4)
	img := resample(src, tr, rect)
	if rect != image.Rect(-4, 0, 0, 4) || img.NRGBAAt(3, 0) != (color.NRGBA{0, 0, 255, 255}) || img.NRGBAAt(0, 0) != (color.NRGBA{200, 100, 50, 255}) {
		t.Errorf("flip: %v %v %v", rect, img.NRGBAAt(3, 0), img.NRGBAAt(0, 0))
	}

	f = newANIFrame(0)
	if f.recolor(src, true) != nil {
		t.Error("an untinted frame was copied")
	}
	f.RGBA = [4]uint8{255, 0, 255, 128}
	if got := f.recolor(src, true).NRGBAAt(1, 1); got != (color.NRGBA{200, 0, 50, 128}) {
		t.Errorf("tint: %v", got)
	}
	if src.NRGBAAt(1, 1) != (color.NRGBA{200, 100, 50, 255}) {
		t.Error("the shared source image was modified")
	}
	f = newANIFrame(0)
	f.GraphicEffect = "LINEARDODGE"
	if got := f.recolor(solid(1, 1, color.NRGBA{0, 0, 0, 255}), true).NRGBAAt(0, 0); got.A != 0 {
		t.Errorf("additive black is visible: %v", got)
	}
	if got := f.recolor(solid(1, 1, color.NRGBA{100, 50, 0, 255}), true).NRGBAAt(0, 0); got != (color.NRGBA{255, 127, 0, 100}) {
		t.Errorf("additive: %v", got)
	}
}

func TestRenderANIFrameWithoutImage(t *testing.T) {
	a, err := ParseANI([]byte(textANI), nil, nil, pvf.EncodingUTF8)
	if err != nil {
		t.Fatal(err)
	}
	var none *npk.PackSet
	if got := MeasureANI(a, none); !got.Empty() {
		t.Errorf("measured %v without packs", got)
	}
	if got := ResolveANIImagePath("a%d.img", none); got != "a0.img" {
		t.Errorf("resolved %s without packs", got)
	}
	r, err := RenderANIFrame(a, 1, none)
	if err != nil || r.Image.Bounds() != image.Rect(0, 0, 1, 1) || r.Image.Pix[3] != 0 || r.DelayMs != ANIDefaultDelayMs || r.OffsetX != 1 || r.OriginY != -2 {
		t.Errorf("empty frame: %+v, %v", r, err)
	}
	if _, err := RenderANIFrame(a, 0, none); err == nil {
		t.Error("no error without packs")
	}
	if _, err := RenderANIFrame(a, 2, none); !errors.Is(err, ErrANIFrameIndex) {
		t.Errorf("out of range: %v", err)
	}
}

func openRealPVF(tb testing.TB) *pvf.Archive {
	tb.Helper()
	path := os.Getenv("PVFFORGE_TEST_PVF")
	if path == "" {
		tb.Skip("PVFFORGE_TEST_PVF not set")
	}
	arc, err := pvf.Open(path, pvf.OpenOptions{})
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(func() { arc.Close() })
	return arc
}

func openRealPacks(tb testing.TB) *npk.PackSet {
	tb.Helper()
	dir := os.Getenv("PVFFORGE_TEST_CLIENT_DIR")
	if dir == "" {
		tb.Skip("PVFFORGE_TEST_CLIENT_DIR not set")
	}
	if _, err := os.Stat(filepath.Join(dir, "ImagePacks2")); err == nil {
		dir = filepath.Join(dir, "ImagePacks2")
	}
	packs, err := npk.OpenPackSet(dir)
	if err != nil {
		tb.Fatal(err)
	}
	return packs
}

func forEachFile(t *testing.T, arc *pvf.Archive, suffix string, fn func(path string, raw []byte)) {
	t.Helper()
	paths := make(chan string, 256)
	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range paths {
				raw, err := arc.ReadFile(path)
				if err != nil {
					t.Errorf("%s: %v", path, err)
					continue
				}
				fn(path, raw)
			}
		}()
	}
	for _, e := range arc.Entries() {
		if strings.HasSuffix(strings.ToLower(e.Path), suffix) {
			paths <- e.Path
		}
	}
	close(paths)
	wg.Wait()
}

func readANI(t *testing.T, arc *pvf.Archive, path string) *ANIAnimation {
	t.Helper()
	raw, err := arc.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	a, err := ParseANI(raw, arc.StringTable(), arc.StringView(), arc.Encoding())
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return a
}

func TestRealANISamples(t *testing.T) {
	arc := openRealPVF(t)
	a := readANI(t, arc, "map/1stbackbone/animation/act3_alter.ani")
	f := a.Frames[0]
	if !a.RawIsBinary || a.FrameMax != 1 || f.ImagePath != "Map/Act3/act3_1st_object.img" || f.ImageIndex != 0 ||
		f.PosX != -91 || f.PosY != -112 || f.DelayMs != 1500 || !f.Interpolation {
		t.Errorf("act3_alter: %+v", a)
	}
	b := readANI(t, arc, "equipment/character/fighter/at_avatar/face/face_g/crazymountstart.ani")
	if b.RawIsBinary || b.FrameMax != 2 || b.Frames[1].ImageIndex != 98 || b.Frames[0].RGBA[3] != 170 {
		t.Errorf("crazymountstart: %+v", b)
	}
}

func TestRealANICorpus(t *testing.T) {
	arc := openRealPVF(t)
	var binaryCount, script, empty, damaged, frames, failed atomic.Int64
	forEachFile(t, arc, ".ani", func(path string, raw []byte) {
		a, err := ParseANI(raw, arc.StringTable(), arc.StringView(), arc.Encoding())
		if err != nil {

			if len(raw) == 1 || strings.HasSuffix(path, "neck_f/groundkickattack.ani") {
				damaged.Add(1)
				return
			}
			if failed.Add(1) <= 20 {
				t.Errorf("%s: %v", path, err)
			}
			return
		}
		switch {
		case len(raw) == 0:
			empty.Add(1)
			return
		case a.RawIsBinary:
			binaryCount.Add(1)
		default:
			script.Add(1)
		}
		frames.Add(int64(len(a.Frames)))
		if failed.Load() < 5 {
			for i := range a.Frames {
				if f := &a.Frames[i]; math.IsNaN(f.ScaleX) || math.IsNaN(f.ScaleY) || math.IsNaN(f.RotateDeg) {
					return
				}
			}
			b, err := ParseANI([]byte(DecompileANI(a)), nil, nil, pvf.EncodingUTF8)
			if err == nil {
				b.RawIsBinary, b.textLoss = a.RawIsBinary, a.textLoss
			}
			if err != nil || !reflect.DeepEqual(a, b) {
				failed.Add(1)
				t.Errorf("%s: text round trip: %v\n got %+v\nwant %+v", path, err, b, a)
			}
		}
	})
	t.Logf("binary %d, script %d, empty %d, damaged %d, frames %d", binaryCount.Load(), script.Load(), empty.Load(), damaged.Load(), frames.Load())
	if binaryCount.Load() == 0 {
		t.Error("no binary animation found")
	}
}

func TestRealANIRender(t *testing.T) {
	arc, packs := openRealPVF(t), openRealPacks(t)
	for _, path := range []string{
		"map/1stbackbone/animation/act3_alter.ani",
		"npc/animation/dnfrider.ani",
		"npc/animation/vendingmachine_pc.ani",
		"aicharacter/_jojochan/swordman/soldoros/animation/move.ani",
		"monster/newmonsters/timegate/iris/animation/bombexplosiondodge.ani",
		"monster/newmonsters/lugaru/firelugaru/animation/rolling.ani",
	} {
		a := readANI(t, arc, path)
		area := MeasureANI(a, packs)
		if area.Empty() {
			t.Errorf("%s: nothing to measure", path)
		}
		visible := 0
		for i := range a.Frames {
			r, err := RenderANIFrame(a, i, packs)
			if err != nil {
				t.Errorf("%s frame %d: %v", path, i, err)
				continue
			}
			for p := 3; p < len(r.Image.Pix); p += 4 {
				if r.Image.Pix[p] != 0 {
					visible++
					break
				}
			}
			if a.Frames[i].ImagePath != "" && !r.Bounds().In(area) {
				t.Errorf("%s frame %d: %v outside of %v", path, i, r.Bounds(), area)
			}
			if r.DelayMs <= 0 || r.OriginX != -r.OffsetX || r.OriginY != -r.OffsetY {
				t.Errorf("%s frame %d: %+v", path, i, r)
			}
		}
		if visible == 0 || a.Width != area.Dx() || a.Height != area.Dy() || a.Width == 0 {
			t.Errorf("%s: %d visible frames, area %v", path, visible, area)
		}
		t.Logf("%s: %d frames, area %v", path, a.FrameMax, area)
	}

	a := readANI(t, arc, "map/1stbackbone/animation/act3_alter.ani")
	src, info, err := packs.GetFrame("sprite/map/act3/act3_1st_object.img", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	r, err := RenderANIFrame(a, 0, packs)
	if err != nil || !bytes.Equal(r.Image.Pix, src.Pix) || r.OffsetX != -91+info.X || r.OffsetY != -112+info.Y || r.DelayMs != 1500 {
		t.Errorf("act3_alter: %v %+v", err, r)
	}
	a.Frames[0].ImagePath = "no/such.img"
	if _, err := RenderANIFrame(a, 0, packs); !errors.Is(err, npk.ErrImageNotFound) {
		t.Errorf("missing image: %v", err)
	}
}

func TestRealANIRenderSweep(t *testing.T) {
	arc, packs := openRealPVF(t), openRealPacks(t)
	var seen, rendered, missing, broken atomic.Int64
	forEachFile(t, arc, ".ani", func(path string, raw []byte) {
		if seen.Add(1)%60 != 0 {
			return
		}
		a, err := ParseANI(raw, arc.StringTable(), arc.StringView(), arc.Encoding())
		if err != nil || len(a.Frames) == 0 {
			return
		}
		i := len(a.Frames) / 2
		r, err := RenderANIFrame(a, i, packs)
		switch {
		case errors.Is(err, npk.ErrImageNotFound):
			missing.Add(1)
		case err != nil:
			if broken.Add(1) <= 5 {
				t.Logf("%s: %v", path, err)
			}
		default:
			rendered.Add(1)
			if b := r.Image.Bounds(); b.Dx() > aniMaxRenderSide || b.Dy() > aniMaxRenderSide {
				t.Errorf("%s: frame of %v", path, b)
			}
		}
	})
	t.Logf("rendered %d, image missing in the client %d, other errors %d", rendered.Load(), missing.Load(), broken.Load())
	if rendered.Load() < 10*missing.Load() || rendered.Load() < 50*broken.Load() {
		t.Error("too few frames could be rendered")
	}
}
