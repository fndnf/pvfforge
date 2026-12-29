package domain

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"math"
	"reflect"
	"strconv"
	"strings"
	"unicode"

	"pvfforge/internal/pvf"
)

const ANIDefaultDelayMs = 100

const aniMaxRenderSide = 4096

var ErrANIFrameIndex = errors.New("ani: frame index out of range")

type ANISpectrum struct {
	Enabled    int
	TermMs     int
	LifeTimeMs int
	Color      [4]uint8
	Effect     string
}

type ANIBox [6]int32

type ANIFrame struct {
	Index      int
	ImagePath  string
	ImageIndex int
	PosX, PosY int
	DelayMs    int

	ScaleX, ScaleY float64
	RotateDeg      float64
	RGBA           [4]uint8

	GraphicEffect string
	EffectArgs    []int32
	Interpolation bool

	DamageBox []ANIBox
	AttackBox []ANIBox

	DamageType string
	FlipType   string
	PlaySound  string
	SetFlag    int32
	LoopStart  bool
	LoopEnd    int32
	Clip       [4]int16
	Loop       int
	Shadow     int
	Coord      int
	Preload    bool

	present uint32
}

type ANIAnimation struct {
	Loop      bool
	Shadow    bool
	Coord     int
	Operation int
	Spectrum  *ANISpectrum

	FrameMax int

	Width, Height int
	Frames        []ANIFrame

	RawIsBinary bool
	ImagePaths  []string

	present  uint32
	textLoss string
}

// TextLoss tells what the text of DecompileANI leaves out of a binary file. It is empty when encoding
// the text again gives an equivalent file, so that the file can be edited as text.
func (a *ANIAnimation) TextLoss() string { return a.textLoss }

const (
	aniLoop           = 0
	aniShadow         = 1
	aniCoord          = 3
	aniImageRate      = 7
	aniImageRotate    = 8
	aniRGBA           = 9
	aniInterpolation  = 10
	aniGraphicEffect  = 11
	aniDelay          = 12
	aniDamageType     = 13
	aniDamageBox      = 14
	aniAttackBox      = 15
	aniPlaySound      = 16
	aniPreload        = 17
	aniSpectrum       = 18
	aniSetFlag        = 23
	aniFlipType       = 24
	aniLoopStart      = 25
	aniLoopEnd        = 26
	aniClip           = 27
	aniOperation      = 28
	aniEffectMono     = 5
	aniEffectDistort  = 6
	aniMinFrameBytes  = 14
	aniMaxPathBytes   = 1024
	aniMinHeaderBytes = 6
)

var (
	aniEffects     = []string{"NONE", "DODGE", "LINEARDODGE", "DARK", "XOR", "MONOCHROME", "SPACEDISTORT"}
	aniDamageTypes = []string{"NORMAL", "SUPERARMOR", "UNBREAKABLE"}
	aniFlipTypes   = []string{"", "HORIZON", "VERTICAL", "ALL"}
)

func enumName(names []string, v int) string {
	if v >= 0 && v < len(names) && names[v] != "" {
		return names[v]
	}
	return strconv.Itoa(v)
}

func newANIFrame(index int) ANIFrame {
	return ANIFrame{Index: index, ScaleX: 1, ScaleY: 1, RGBA: [4]uint8{255, 255, 255, 255}}
}

func (f *ANIFrame) mark(prop int)     { f.present |= 1 << prop }
func (f *ANIFrame) has(prop int) bool { return f.present&(1<<prop) != 0 }

type aniReader struct {
	data []byte
	pos  int
	err  error

	loss string
	used map[int]bool

	aniQuirks
}

func (r *aniReader) lose(format string, args ...any) {
	if r.loss == "" {
		r.loss = fmt.Sprintf(format, args...)
	}
}

// flag reads a byte that the text shows as 0 or 1.
func (r *aniReader) flag() bool {
	v := r.u8()
	if v > 1 {
		r.lose("a 0/1 flag has the value %d", v)
	}
	return v != 0
}

func (r *aniReader) enum(names []string) (string, int) {
	v := r.u16()
	if v >= len(names) || names[v] == "" {
		r.lose("a property has the unknown value %d", v)
	}
	return enumName(names, v), v
}

// aniQuirks are defects of files written by community tools.
type aniQuirks struct {
	omitsZeroCount bool
	shortCoord     bool
}

func (r *aniReader) take(n int) []byte {
	if r.err == nil && (n < 0 || n > len(r.data)-r.pos) {
		r.err = fmt.Errorf("ani: truncated at offset %d (need %d bytes)", r.pos, n)
	}
	if r.err != nil {
		return nil
	}
	b := r.data[r.pos : r.pos+n]
	r.pos += n
	return b
}

func (r *aniReader) u8() int {
	if b := r.take(1); b != nil {
		return int(b[0])
	}
	return 0
}

func (r *aniReader) u16() int {
	if b := r.take(2); b != nil {
		return int(binary.LittleEndian.Uint16(b))
	}
	return 0
}

func (r *aniReader) coord() int {
	if r.shortCoord {
		return r.u8()
	}
	return r.u16()
}

func (r *aniReader) i16() int16 { return int16(r.u16()) }

func (r *aniReader) i32() int32 {
	if b := r.take(4); b != nil {
		return int32(binary.LittleEndian.Uint32(b))
	}
	return 0
}

func (r *aniReader) f32() float64 {
	return float64(math.Float32frombits(uint32(r.i32())))
}

func (r *aniReader) rgba() (c [4]uint8) {
	copy(c[:], r.take(4))
	return c
}

func (r *aniReader) str(enc pvf.Encoding) string {
	n := int(r.i32())
	if r.err == nil && (n < 0 || n > aniMaxPathBytes) {
		r.err = fmt.Errorf("ani: implausible string length %d at offset %d", n, r.pos-4)
	}
	raw := r.take(n)
	s, err := pvf.DecodeText(raw, enc)
	if err != nil {
		s = string(raw)
	}
	if strings.ContainsFunc(s, func(c rune) bool { return c == '`' || c == unicode.ReplacementChar || unicode.IsControl(c) }) {
		r.lose("the name %q cannot be written as text", s)
	}
	return s
}

func (r *aniReader) header(enc pvf.Encoding) (frames int, images []string) {
	frames = r.u16()
	n := r.u16()
	if r.err == nil && (n*4 > len(r.data) || frames*aniMinFrameBytes > len(r.data)) {
		r.err = fmt.Errorf("ani: implausible header (%d frames, %d images in %d bytes)", frames, n, len(r.data))
	}
	for i := 0; i < n && r.err == nil; i++ {
		images = append(images, r.str(enc))
	}
	return frames, images
}

func IsBinaryANI(raw []byte) bool {
	if len(raw) < aniMinHeaderBytes || pvf.IsBinaryScript(raw) {
		return false
	}
	r := aniReader{data: raw}
	frames, _ := r.header(pvf.EncodingUTF8)
	globals := r.u16()
	return r.err == nil && globals <= 32 && frames*aniMinFrameBytes <= len(raw)-r.pos
}

func ParseANI(raw []byte, st *pvf.StringTable, sv *pvf.StringView, enc pvf.Encoding) (*ANIAnimation, error) {
	var a *ANIAnimation
	var err error
	switch {
	case len(raw) == 0:
		a = &ANIAnimation{}
	case pvf.IsBinaryScript(raw):
		if st == nil {
			return nil, errors.New("ani: a compiled script needs a string table")
		}
		var tokens []pvf.Token
		if tokens, err = pvf.DecodeTokens(raw); err == nil {
			a, err = parseScriptANI(tokens, st, sv)
		}
	case IsBinaryANI(raw):
		a, err = parseBinaryANI(raw, enc)
	default:
		a, err = parseTextANI(raw, enc)
	}
	if err != nil {
		return nil, err
	}
	a.FrameMax = len(a.Frames)
	seen := map[string]bool{"": true}
	for i := range a.Frames {
		if p := a.Frames[i].ImagePath; !seen[strings.ToLower(p)] {
			seen[strings.ToLower(p)] = true
			a.ImagePaths = append(a.ImagePaths, p)
		}
	}
	return a, nil
}

// parseBinaryANI falls back to the known quirks when a file does not fit the format exactly. Stray
// bytes after the last frame are ignored.
func parseBinaryANI(raw []byte, enc pvf.Encoding) (*ANIAnimation, error) {
	a, rest, err := readBinaryANI(raw, enc, aniQuirks{})
	if err == nil && rest == 0 {
		return a, nil
	}
	for _, q := range []aniQuirks{{omitsZeroCount: true}, {shortCoord: true}, {true, true}} {
		if b, rest, err := readBinaryANI(raw, enc, q); err == nil && rest == 0 {
			b.textLoss = "the file deviates from the standard format"
			return b, nil
		}
	}
	if err == nil {
		a.textLoss = fmt.Sprintf("the file has %d stray byte(s) after the last frame", rest)
	}
	return a, err
}

func readBinaryANI(raw []byte, enc pvf.Encoding, quirks aniQuirks) (*ANIAnimation, int, error) {
	r := &aniReader{data: raw, used: make(map[int]bool), aniQuirks: quirks}
	a := &ANIAnimation{RawIsBinary: true}
	frameCount, images := r.header(enc)
	for n := r.u16(); n > 0 && r.err == nil; n-- {
		id := r.u16()
		if r.err != nil {
			break
		}
		switch id {
		case aniLoop:
			a.Loop = r.flag()
		case aniShadow:
			a.Shadow = r.flag()
		case aniCoord:
			a.Coord = r.coord()
		case aniOperation:
			a.Operation = r.u16()
		case aniSpectrum:
			s := &ANISpectrum{Enabled: r.u8(), TermMs: int(r.i32()), LifeTimeMs: int(r.i32())}
			s.Color = r.rgba()
			s.Effect, _ = r.enum(aniEffects)
			a.Spectrum = s
		default:
			return nil, 0, fmt.Errorf("ani: unknown animation property %d at offset %d", id, r.pos-2)
		}
		if a.present&(1<<id) != 0 {
			r.lose("an animation property is stored twice")
		}
		a.present |= 1 << id
	}
	for i := 0; i < frameCount && r.err == nil; i++ {
		f, err := r.frame(i, images, enc)
		if err != nil {
			return nil, 0, err
		}
		a.Frames = append(a.Frames, f)
	}
	if r.err != nil {
		return nil, 0, r.err
	}
	if len(r.used) < len(images) {
		r.lose("%d listed image(s) are not used by any frame", len(images)-len(r.used))
	}
	a.textLoss = r.loss
	return a, len(raw) - r.pos, nil
}

func (r *aniReader) frame(index int, images []string, enc pvf.Encoding) (ANIFrame, error) {
	f := newANIFrame(index)
	for n := r.u16(); n > 0 && r.err == nil; n-- {
		id := r.u16()
		var box ANIBox
		for i := range box {
			box[i] = r.i32()
		}
		switch {
		case r.err != nil:
		case id == aniDamageBox:
			f.DamageBox = append(f.DamageBox, box)
		case id == aniAttackBox:
			f.AttackBox = append(f.AttackBox, box)
		default:
			return f, fmt.Errorf("ani: frame %d: unknown box type %d", index, id)
		}
	}
	if img := int(r.i16()); img >= 0 {
		f.ImageIndex = r.u16()
		if r.err == nil && img >= len(images) {
			return f, fmt.Errorf("ani: frame %d: image %d of %d", index, img, len(images))
		}
		if r.err == nil {
			f.ImagePath, r.used[img] = images[img], true
			if f.ImagePath == "" {
				r.lose("frame %d uses an image without a name", index)
			}
		}
	}
	f.PosX, f.PosY = int(r.i32()), int(r.i32())
	props := 0
	if !r.omitsZeroCount || r.pos < len(r.data) {
		props = r.u16()
		if props == 0 && r.omitsZeroCount && r.err == nil {
			r.pos -= 2
		}
	}
	for n := props; n > 0 && r.err == nil; n-- {
		id := r.u16()
		if r.err != nil {
			break
		}
		switch id {
		case aniLoop:
			f.Loop = r.u8()
		case aniShadow:
			f.Shadow = r.u8()
		case aniCoord:
			f.Coord = r.coord()
		case aniImageRate:
			f.ScaleX, f.ScaleY = r.f32(), r.f32()
		case aniImageRotate:
			f.RotateDeg = r.f32()
		case aniRGBA:
			f.RGBA = r.rgba()
		case aniInterpolation:
			f.Interpolation = r.flag()
		case aniGraphicEffect:
			var effect int
			f.GraphicEffect, effect = r.enum(aniEffects)
			f.EffectArgs = nil
			switch effect {
			case aniEffectMono:
				f.EffectArgs = []int32{int32(r.u8()), int32(r.u8()), int32(r.u8())}
			case aniEffectDistort:
				f.EffectArgs = []int32{int32(r.i16()), int32(r.i16())}
			}
		case aniDelay:
			f.DelayMs = int(r.i32())
		case aniDamageType:
			f.DamageType, _ = r.enum(aniDamageTypes)
		case aniPlaySound:
			f.PlaySound = r.str(enc)
		case aniPreload:
			f.Preload = true
		case aniSetFlag:
			f.SetFlag = r.i32()
		case aniFlipType:
			f.FlipType, _ = r.enum(aniFlipTypes)
		case aniLoopStart:
			f.LoopStart = true
		case aniLoopEnd:
			f.LoopEnd = r.i32()
		case aniClip:
			for i := range f.Clip {
				f.Clip[i] = r.i16()
			}
		default:
			return f, fmt.Errorf("ani: frame %d: unknown property %d at offset %d", index, id, r.pos-2)
		}
		if f.has(id) {
			r.lose("frame %d stores a property twice", index)
		}
		f.mark(id)
	}
	return f, nil
}

func parseTextANI(raw []byte, enc pvf.Encoding) (*ANIAnimation, error) {
	text, err := pvf.DecodeText(raw, enc)
	if err != nil {
		return nil, fmt.Errorf("ani: %w", err)
	}
	if !strings.Contains(strings.ToUpper(text), "[FRAME") {
		return nil, errors.New("ani: neither a binary nor a script animation")
	}
	st := pvf.NewStringTable(pvf.EncodingUTF8)
	tokens, errs := pvf.CompileToTokens(strings.TrimPrefix(text, "\ufeff"), st, false)
	if len(errs) > 0 {
		return nil, fmt.Errorf("ani: %w", errs[0])
	}
	return parseScriptANI(tokens, st, nil)
}

type aniArgs struct {
	nums []float64
	strs []string
}

func (v aniArgs) num(i int) float64 {
	if i < len(v.nums) {
		return v.nums[i]
	}
	return 0
}

func (v aniArgs) int(i int) int { return int(v.num(i)) }

func (v aniArgs) str() string {
	if len(v.strs) > 0 {
		return v.strs[0]
	}
	return ""
}

func (v aniArgs) color() (c [4]uint8) {
	for i := range c {
		c[i] = uint8(min(max(v.int(i), 0), 255))
	}
	return c
}

func parseScriptANI(tokens []pvf.Token, st *pvf.StringTable, sv *pvf.StringView) (*ANIAnimation, error) {
	a := &ANIAnimation{}
	hasFrameTag := false
	for i := 0; i < len(tokens); {
		if tokens[i].Type != pvf.TokenSection {
			i++
			continue
		}
		name, _ := st.Get(int(tokens[i].Value))
		name = strings.ToUpper(strings.TrimSpace(name))
		i++
		var v aniArgs
		for ; i < len(tokens) && tokens[i].Type != pvf.TokenSection; i++ {
			switch t := tokens[i]; t.Type {
			case pvf.TokenInt, pvf.TokenIntEx:
				v.nums = append(v.nums, float64(t.Int32()))
			case pvf.TokenFloat:
				v.nums = append(v.nums, float64(t.Float32()))
			default:
				s, _ := resolveTokenStr(tokens, i, st, sv)
				v.strs = append(v.strs, s)
			}
		}
		if name == "[FRAME MAX]" {
			hasFrameTag = true
			continue
		}
		if num, ok := strings.CutPrefix(name, "[FRAME"); ok {
			if _, err := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(num, "]"))); err == nil {
				a.Frames = append(a.Frames, newANIFrame(len(a.Frames)))
				hasFrameTag = true
				continue
			}
		}
		if len(a.Frames) == 0 {
			a.setGlobal(name, v)
		} else {
			a.Frames[len(a.Frames)-1].set(name, v)
		}
	}
	if !hasFrameTag && len(tokens) > 0 {
		return nil, errors.New("ani: script has no [FRAME MAX] or [FRAME000]")
	}
	return a, nil
}

func (a *ANIAnimation) spectrum() *ANISpectrum {
	if a.Spectrum == nil {
		a.Spectrum = &ANISpectrum{Effect: aniEffects[0]}
		a.present |= 1 << aniSpectrum
	}
	return a.Spectrum
}

func (a *ANIAnimation) setGlobal(name string, v aniArgs) {
	switch name {
	case "[LOOP]":
		a.Loop = v.int(0) != 0
		a.present |= 1 << aniLoop
	case "[SHADOW]":
		a.Shadow = v.int(0) != 0
		a.present |= 1 << aniShadow
	case "[COORD]":
		a.Coord = v.int(0)
		a.present |= 1 << aniCoord
	case "[OPERATION]":
		a.Operation = v.int(0)
		a.present |= 1 << aniOperation
	case "[SPECTRUM]":
		a.spectrum().Enabled = v.int(0)
	case "[SPECTRUM TERM]":
		a.spectrum().TermMs = v.int(0)
	case "[SPECTRUM LIFE TIME]":
		a.spectrum().LifeTimeMs = v.int(0)
	case "[SPECTRUM COLOR]":
		a.spectrum().Color = v.color()
	case "[SPECTRUM EFFECT]":
		a.spectrum().Effect = strings.ToUpper(v.str())
	}
}

func (f *ANIFrame) set(name string, v aniArgs) {
	prop := -1
	switch name {
	case "[IMAGE]":
		f.ImagePath, f.ImageIndex = v.str(), v.int(0)
	case "[IMAGE POS]":
		f.PosX, f.PosY = v.int(0), v.int(1)
	case "[LOOP]":
		f.Loop, prop = v.int(0), aniLoop
	case "[SHADOW]":
		f.Shadow, prop = v.int(0), aniShadow
	case "[COORD]":
		f.Coord, prop = v.int(0), aniCoord
	case "[IMAGE RATE]":
		if len(v.nums) > 0 {
			f.ScaleX, f.ScaleY, prop = v.num(0), v.num(0), aniImageRate
			if len(v.nums) > 1 {
				f.ScaleY = v.num(1)
			}
		}
	case "[IMAGE ROTATE]":
		f.RotateDeg, prop = v.num(0), aniImageRotate
	case "[RGBA]":
		f.RGBA, prop = v.color(), aniRGBA
	case "[INTERPOLATION]":
		f.Interpolation, prop = v.int(0) != 0, aniInterpolation
	case "[GRAPHIC EFFECT]":
		f.GraphicEffect, prop = strings.ToUpper(v.str()), aniGraphicEffect
		f.EffectArgs = nil
		for i := range v.nums {
			f.EffectArgs = append(f.EffectArgs, int32(v.int(i)))
		}
	case "[DELAY]":
		f.DelayMs, prop = v.int(0), aniDelay
	case "[DAMAGE TYPE]":
		f.DamageType, prop = strings.ToUpper(v.str()), aniDamageType
	case "[DAMAGE BOX]":
		f.DamageBox = append(f.DamageBox, v.boxes()...)
	case "[ATTACK BOX]":
		f.AttackBox = append(f.AttackBox, v.boxes()...)
	case "[PLAY SOUND]":
		f.PlaySound, prop = v.str(), aniPlaySound
	case "[PRELOAD]":
		f.Preload, prop = true, aniPreload
	case "[SET FLAG]":
		f.SetFlag, prop = int32(v.int(0)), aniSetFlag
	case "[FLIP TYPE]":
		f.FlipType, prop = strings.ToUpper(v.str()), aniFlipType
	case "[LOOP START]":
		f.LoopStart, prop = true, aniLoopStart
	case "[LOOP END]":
		f.LoopEnd, prop = int32(v.int(0)), aniLoopEnd
	case "[CLIP]":
		for i := range f.Clip {
			f.Clip[i] = int16(v.int(i))
		}
		prop = aniClip
	}
	if prop >= 0 {
		f.mark(prop)
	}
}

func (v aniArgs) boxes() []ANIBox {
	var out []ANIBox
	for i := 0; i+6 <= len(v.nums); i += 6 {
		var b ANIBox
		for j := range b {
			b[j] = int32(v.int(i + j))
		}
		out = append(out, b)
	}
	return out
}

func DecompileANI(anim *ANIAnimation) string {
	var sb strings.Builder
	sb.WriteString("#PVF_File\r\n")
	if anim == nil {
		return sb.String()
	}
	tag := func(indent, name string, values ...string) {
		sb.WriteString(indent + "[" + name + "]\r\n")
		if len(values) > 0 {
			sb.WriteString(indent + "\t" + strings.Join(values, "\t") + "\r\n")
		}
	}
	num := func(v int) string { return strconv.Itoa(v) }
	flag := func(v bool) string {
		if v {
			return "1"
		}
		return "0"
	}
	quote := func(s string) string { return "`" + strings.ReplaceAll(s, "`", "'") + "`" }
	float := func(v float64) string { return pvf.FormatFloat(float32(v)) }
	color := func(c [4]uint8) []string {
		return []string{num(int(c[0])), num(int(c[1])), num(int(c[2])), num(int(c[3]))}
	}

	global := func(prop int, nonDefault bool) bool { return nonDefault || anim.present&(1<<prop) != 0 }
	sb.WriteString("\r\n")
	if global(aniLoop, anim.Loop) {
		tag("", "LOOP", flag(anim.Loop))
	}
	if global(aniShadow, anim.Shadow) {
		tag("", "SHADOW", flag(anim.Shadow))
	}
	if global(aniCoord, anim.Coord != 0) {
		tag("", "COORD", num(anim.Coord))
	}
	if global(aniOperation, anim.Operation != 0) {
		tag("", "OPERATION", num(anim.Operation))
	}
	if s := anim.Spectrum; s != nil {
		tag("", "SPECTRUM", num(s.Enabled))
		tag("\t", "SPECTRUM TERM", num(s.TermMs))
		tag("\t", "SPECTRUM LIFE TIME", num(s.LifeTimeMs))
		tag("\t", "SPECTRUM COLOR", color(s.Color)...)
		tag("\t", "SPECTRUM EFFECT", quote(s.Effect))
	}
	tag("", "FRAME MAX", num(len(anim.Frames)))

	for i := range anim.Frames {
		f := &anim.Frames[i]
		sb.WriteString(fmt.Sprintf("\r\n[FRAME%03d]\r\n", i))
		tag("\t", "IMAGE", quote(f.ImagePath), num(f.ImageIndex))
		tag("\t", "IMAGE POS", num(f.PosX), num(f.PosY))
		prop := func(id int, nonDefault bool, name string, values ...string) {
			if nonDefault || f.has(id) {
				tag("\t", name, values...)
			}
		}
		prop(aniLoop, f.Loop != 0, "LOOP", num(f.Loop))
		prop(aniShadow, f.Shadow != 0, "SHADOW", num(f.Shadow))
		prop(aniCoord, f.Coord != 0, "COORD", num(f.Coord))
		prop(aniPreload, f.Preload, "PRELOAD")
		prop(aniImageRate, f.ScaleX != 1 || f.ScaleY != 1, "IMAGE RATE", float(f.ScaleX), float(f.ScaleY))
		prop(aniImageRotate, f.RotateDeg != 0, "IMAGE ROTATE", float(f.RotateDeg))
		prop(aniRGBA, f.RGBA != [4]uint8{255, 255, 255, 255}, "RGBA", color(f.RGBA)...)
		prop(aniInterpolation, f.Interpolation, "INTERPOLATION", flag(f.Interpolation))
		effect := []string{quote(f.GraphicEffect)}
		for _, arg := range f.EffectArgs {
			effect = append(effect, num(int(arg)))
		}
		prop(aniGraphicEffect, f.GraphicEffect != "", "GRAPHIC EFFECT", effect...)
		prop(aniDelay, f.DelayMs != 0, "DELAY", num(f.DelayMs))
		prop(aniDamageType, f.DamageType != "", "DAMAGE TYPE", quote(f.DamageType))
		prop(aniPlaySound, f.PlaySound != "", "PLAY SOUND", quote(f.PlaySound))
		prop(aniSetFlag, f.SetFlag != 0, "SET FLAG", num(int(f.SetFlag)))
		prop(aniFlipType, f.FlipType != "", "FLIP TYPE", quote(f.FlipType))
		prop(aniLoopStart, f.LoopStart, "LOOP START")
		prop(aniLoopEnd, f.LoopEnd != 0, "LOOP END", num(int(f.LoopEnd)))
		prop(aniClip, f.Clip != [4]int16{}, "CLIP",
			num(int(f.Clip[0])), num(int(f.Clip[1])), num(int(f.Clip[2])), num(int(f.Clip[3])))
		for _, boxes := range []struct {
			name string
			list []ANIBox
		}{{"DAMAGE BOX", f.DamageBox}, {"ATTACK BOX", f.AttackBox}} {
			for _, b := range boxes.list {
				values := make([]string, len(b))
				for j, v := range b {
					values[j] = num(int(v))
				}
				tag("\t", boxes.name, values...)
			}
		}
	}
	return sb.String()
}

type ANIRenderedFrame struct {
	FrameIndex int

	Image            *image.NRGBA
	OffsetX, OffsetY int
	OriginX, OriginY int
	DelayMs          int

	Additive bool
}

func (r *ANIRenderedFrame) Bounds() image.Rectangle {
	return r.Image.Bounds().Sub(r.Image.Bounds().Min).Add(image.Pt(r.OffsetX, r.OffsetY))
}

type ANIImageIndex interface {
	HasImage(path string) bool
	ListImages(prefix string, limit int) []string
}

type ANIImages[Frame any] interface {
	ANIImageIndex
	GetFrame(path string, frame, palette int) (*image.NRGBA, Frame, error)
}

type ANIImageSheet[Frame any] interface {
	Frame(index int) (Frame, error)
}

type ANIImageSheets[Frame any, Sheet ANIImageSheet[Frame]] interface {
	ANIImageIndex
	OpenIMG(path string) (Sheet, error)
}

func isNilSource(source any) bool {
	v := reflect.ValueOf(source)
	return !v.IsValid() || v.Kind() == reflect.Pointer && v.IsNil()
}

func frameRect(info any) (image.Rectangle, error) {
	v := reflect.ValueOf(info)
	var out [4]int
	for i, name := range []string{"X", "Y", "Width", "Height"} {
		if v.Kind() != reflect.Struct || !v.FieldByName(name).IsValid() || !v.FieldByName(name).CanInt() {
			return image.Rectangle{}, fmt.Errorf("ani: %T has no integer field %s", info, name)
		}
		out[i] = int(v.FieldByName(name).Int())
	}
	return image.Rect(out[0], out[1], out[0]+out[2], out[1]+out[3]), nil
}

func ResolveANIImagePath(path string, packs ANIImageIndex) string {
	verb := strings.IndexByte(path, '%')
	if verb < 0 {
		return path
	}
	zero, digits := expandANITemplate(path)
	if digits == 0 || isNilSource(packs) || packs.HasImage(zero) {
		return zero
	}
	suffix := strings.ToLower(zero[verb+digits:])
	prefix := strings.ToLower(strings.ReplaceAll(path[:verb], "\\", "/"))
	if !strings.HasPrefix(prefix, "sprite/") {
		prefix = "sprite/" + prefix
	}
	for _, candidate := range packs.ListImages(prefix, 4096) {
		rest := candidate[len(prefix):]
		n := 0
		for n < len(rest) && rest[n] >= '0' && rest[n] <= '9' {
			n++
		}
		if n >= digits && rest[n:] == suffix {
			return candidate
		}
	}
	return zero
}

func expandANITemplate(path string) (zero string, digits int) {
	var sb strings.Builder
	end := -1
	for i := 0; i < len(path); i++ {
		if path[i] == '%' {
			j := i + 1
			for j < len(path) && path[j] >= '0' && path[j] <= '9' {
				j++
			}
			if j < len(path) && path[j] == 'd' {
				width, _ := strconv.Atoi(path[i+1 : j])
				width = min(max(width, 1), 16)
				if end < 0 || end == i {
					digits += width
					end = j + 1
				}
				sb.WriteString(strings.Repeat("0", width))
				i = j
				continue
			}
		}
		sb.WriteByte(path[i])
	}
	return sb.String(), digits
}

type aniTransform struct {
	a, b, c, d, tx, ty float64
}

func (f *ANIFrame) transform(offset image.Point) aniTransform {
	sx, sy := f.ScaleX, f.ScaleY
	if f.FlipType == "HORIZON" || f.FlipType == "ALL" {
		sx = -sx
	}
	if f.FlipType == "VERTICAL" || f.FlipType == "ALL" {
		sy = -sy
	}
	sin, cos := math.Sincos(f.RotateDeg * math.Pi / 180)
	t := aniTransform{a: cos * sx, b: -sin * sy, c: sin * sx, d: cos * sy}
	x, y := float64(f.PosX+offset.X), float64(f.PosY+offset.Y)
	t.tx, t.ty = t.a*x+t.b*y, t.c*x+t.d*y
	return t
}

func (t aniTransform) bounds(w, h int) image.Rectangle {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, p := range [4][2]float64{{0, 0}, {float64(w), 0}, {0, float64(h)}, {float64(w), float64(h)}} {
		x, y := t.a*p[0]+t.b*p[1]+t.tx, t.c*p[0]+t.d*p[1]+t.ty
		minX, maxX = min(minX, x), max(maxX, x)
		minY, maxY = min(minY, y), max(maxY, y)
	}
	const limit, eps = 1 << 24, 1e-3
	clamp := func(v float64) int { return int(min(max(v, -limit), limit)) }
	return image.Rect(clamp(math.Floor(minX+eps)), clamp(math.Floor(minY+eps)),
		clamp(math.Ceil(maxX-eps)), clamp(math.Ceil(maxY-eps)))
}

func RenderANIFrame[Frame any](anim *ANIAnimation, frameIdx int, packs ANIImages[Frame]) (*ANIRenderedFrame, error) {
	if anim == nil || frameIdx < 0 || frameIdx >= len(anim.Frames) {
		return nil, fmt.Errorf("%w: %d", ErrANIFrameIndex, frameIdx)
	}
	f := &anim.Frames[frameIdx]
	out := &ANIRenderedFrame{FrameIndex: frameIdx, DelayMs: f.DelayMs}
	if f.DelayMs <= 0 {
		out.DelayMs = ANIDefaultDelayMs
	}
	blank := func() *ANIRenderedFrame {
		out.Image = image.NewNRGBA(image.Rect(0, 0, 1, 1))
		out.OffsetX, out.OffsetY = f.PosX, f.PosY
		out.OriginX, out.OriginY = -f.PosX, -f.PosY
		return out
	}
	if f.ImagePath == "" {
		return blank(), nil
	}
	if isNilSource(packs) {
		return nil, fmt.Errorf("ani: frame %d: no image packs loaded", frameIdx)
	}
	src, info, err := packs.GetFrame(ResolveANIImagePath(f.ImagePath, packs), f.ImageIndex, 0)
	if err != nil {
		return nil, fmt.Errorf("ani: frame %d: %w", frameIdx, err)
	}
	area, err := frameRect(info)
	if err != nil {
		return nil, err
	}
	t := f.transform(area.Min)
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if w == 0 || h == 0 || t.a*t.d-t.b*t.c == 0 {
		return blank(), nil
	}

	img, rect := src, t.bounds(w, h)
	if t.a != 1 || t.d != 1 || t.b != 0 || t.c != 0 {

		if rect.Dx() > aniMaxRenderSide || rect.Dy() > aniMaxRenderSide {
			const half = aniMaxRenderSide / 2
			rect = rect.Intersect(image.Rect(-half, -half, half, half))
		}
		if rect.Empty() {
			return blank(), nil
		}
		img = resample(src, t, rect)
	}
	if colored := f.recolor(img, img == src); colored != nil {
		img = colored
	}
	out.Image = img
	out.Additive = f.additive()
	out.OffsetX, out.OffsetY = rect.Min.X, rect.Min.Y
	out.OriginX, out.OriginY = -rect.Min.X, -rect.Min.Y
	return out, nil
}

func (f *ANIFrame) additive() bool {
	return f.GraphicEffect == "LINEARDODGE" || f.GraphicEffect == "DODGE"
}

func resample(src *image.NRGBA, t aniTransform, rect image.Rectangle) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	det := t.a*t.d - t.b*t.c
	ia, ib, ic, id := t.d/det, -t.b/det, -t.c/det, t.a/det
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	for y := 0; y < rect.Dy(); y++ {
		row := dst.Pix[y*dst.Stride:]
		dy := float64(rect.Min.Y+y) + 0.5 - t.ty
		for x := 0; x < rect.Dx(); x++ {
			dx := float64(rect.Min.X+x) + 0.5 - t.tx
			u, v := ia*dx+ib*dy, ic*dx+id*dy
			if u < -0.5 || v < -0.5 || u > float64(w)+0.5 || v > float64(h)+0.5 {
				continue
			}
			u, v = u-0.5, v-0.5
			x0, y0 := int(math.Floor(u)), int(math.Floor(v))
			fx, fy := u-float64(x0), v-float64(y0)
			var r, g, b, a float64
			for i := 0; i < 4; i++ {
				px, py := x0+i&1, y0+i>>1
				if px < 0 || py < 0 || px >= w || py >= h {
					continue
				}
				wx, wy := fx, fy
				if i&1 == 0 {
					wx = 1 - fx
				}
				if i>>1 == 0 {
					wy = 1 - fy
				}
				p := src.Pix[py*src.Stride+px*4:]
				weight := wx * wy * float64(p[3])
				r += weight * float64(p[0])
				g += weight * float64(p[1])
				b += weight * float64(p[2])
				a += weight
			}
			if a < 0.5 {
				continue
			}
			row[x*4] = uint8(r/a + 0.5)
			row[x*4+1] = uint8(g/a + 0.5)
			row[x*4+2] = uint8(b/a + 0.5)
			row[x*4+3] = uint8(a + 0.5)
		}
	}
	return dst
}

func (f *ANIFrame) recolor(img *image.NRGBA, shared bool) *image.NRGBA {
	mono := f.GraphicEffect == "MONOCHROME"
	additive := f.additive()
	if f.RGBA == [4]uint8{255, 255, 255, 255} && !mono && !additive {
		return nil
	}
	dst := img
	if shared {
		dst = image.NewNRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	}
	tint := [4]uint32{uint32(f.RGBA[0]), uint32(f.RGBA[1]), uint32(f.RGBA[2]), uint32(f.RGBA[3])}
	monoTint := [3]uint32{255, 255, 255}
	if mono {
		for i := 0; i < len(f.EffectArgs) && i < 3; i++ {
			monoTint[i] = uint32(min(max(f.EffectArgs[i], 0), 255))
		}
	}
	for y := 0; y < dst.Bounds().Dy(); y++ {
		in, out := img.Pix[y*img.Stride:], dst.Pix[y*dst.Stride:]
		for x := 0; x < dst.Bounds().Dx()*4; x += 4 {
			r, g, b, a := uint32(in[x]), uint32(in[x+1]), uint32(in[x+2]), uint32(in[x+3])
			if mono {
				gray := (r*299 + g*587 + b*114) / 1000
				r, g, b = gray*monoTint[0]/255, gray*monoTint[1]/255, gray*monoTint[2]/255
			}
			r, g, b, a = r*tint[0]/255, g*tint[1]/255, b*tint[2]/255, a*tint[3]/255
			if additive {

				m := max(r, g, b)
				if m > 0 {
					r, g, b = r*255/m, g*255/m, b*255/m
				}
				a = a * m / 255
			}
			out[x], out[x+1], out[x+2], out[x+3] = uint8(r), uint8(g), uint8(b), uint8(a)
		}
	}
	return dst
}

func MeasureANI[Frame any, Sheet ANIImageSheet[Frame]](anim *ANIAnimation, packs ANIImageSheets[Frame, Sheet]) image.Rectangle {
	var total image.Rectangle
	if anim == nil || isNilSource(packs) {
		return total
	}
	for i := range anim.Frames {
		f := &anim.Frames[i]
		if f.ImagePath == "" {
			continue
		}
		m, err := packs.OpenIMG(ResolveANIImagePath(f.ImagePath, packs))
		if err != nil {
			continue
		}
		info, err := m.Frame(f.ImageIndex)
		if err != nil {
			continue
		}
		area, err := frameRect(info)
		if err != nil || area.Empty() {
			continue
		}
		total = total.Union(f.transform(area.Min).bounds(area.Dx(), area.Dy()))
	}
	const half = aniMaxRenderSide / 2
	if total.Dx() > aniMaxRenderSide || total.Dy() > aniMaxRenderSide {
		total = total.Intersect(image.Rect(-half, -half, half, half))
	}
	anim.Width, anim.Height = total.Dx(), total.Dy()
	return total
}
