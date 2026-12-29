package domain

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"pvfforge/internal/pvf"
)

// aniTag describes the values of a text tag, one letter each: f is a 0/1 flag, b a uint8, h a uint16,
// s an int16, i an int32, r a float32, t a string, E a graphic effect with its parameters, S, D and F the
// name of a graphic effect, damage type or flip type.
type aniTag struct {
	prop int
	args string
}

var aniGlobalTags = map[string]aniTag{
	"[LOOP]":      {aniLoop, "f"},
	"[SHADOW]":    {aniShadow, "f"},
	"[COORD]":     {aniCoord, "h"},
	"[OPERATION]": {aniOperation, "h"},
}

// aniSpectrumTags are the parts of the spectrum property, in the order in which they are stored.
var aniSpectrumTags = []struct{ name, args string }{
	{"[SPECTRUM]", "b"},
	{"[SPECTRUM TERM]", "i"},
	{"[SPECTRUM LIFE TIME]", "i"},
	{"[SPECTRUM COLOR]", "bbbb"},
	{"[SPECTRUM EFFECT]", "S"},
}

var aniFrameTags = map[string]aniTag{
	"[LOOP]":           {aniLoop, "b"},
	"[SHADOW]":         {aniShadow, "b"},
	"[COORD]":          {aniCoord, "h"},
	"[IMAGE RATE]":     {aniImageRate, "rr"},
	"[IMAGE ROTATE]":   {aniImageRotate, "r"},
	"[RGBA]":           {aniRGBA, "bbbb"},
	"[INTERPOLATION]":  {aniInterpolation, "f"},
	"[GRAPHIC EFFECT]": {aniGraphicEffect, "E"},
	"[DELAY]":          {aniDelay, "i"},
	"[DAMAGE TYPE]":    {aniDamageType, "D"},
	"[PLAY SOUND]":     {aniPlaySound, "t"},
	"[PRELOAD]":        {aniPreload, ""},
	"[SET FLAG]":       {aniSetFlag, "i"},
	"[FLIP TYPE]":      {aniFlipType, "F"},
	"[LOOP START]":     {aniLoopStart, ""},
	"[LOOP END]":       {aniLoopEnd, "i"},
	"[CLIP]":           {aniClip, "ssss"},
}

type aniProp struct {
	id   int
	data []byte
}

type aniSection struct {
	name string
	args []pvf.Token
	line int
}

type aniEncoder struct {
	st     *pvf.StringTable
	enc    pvf.Encoding
	images []string
	errs   []pvf.CompileError
}

// CompileANI encodes the text form of an animation, as DecompileANI writes it, in the compact binary
// format of the client. Text that the format cannot represent exactly is an error.
func CompileANI(text string, enc pvf.Encoding) ([]byte, []pvf.CompileError) {
	text = strings.TrimPrefix(text, "\ufeff")
	e := &aniEncoder{st: pvf.NewStringTable(pvf.EncodingUTF8), enc: enc}
	tokens, errs := pvf.CompileToTokens(text, e.st, false)
	if len(errs) > 0 {
		return nil, errs
	}
	secs := e.sections(tokens, aniSectionLines(text))

	isFrame := func(s aniSection) bool { _, ok := aniFrameNumber(s.name); return ok }
	first := slices.IndexFunc(secs, isFrame)
	if first < 0 {
		first = len(secs)
	}
	globals, frameMax := e.globals(secs[:first])
	var frames []byte
	count := 0
	for rest := secs[first:]; len(rest) > 0; count++ {
		end := 1 + slices.IndexFunc(rest[1:], isFrame)
		if end == 0 {
			end = len(rest)
		}
		frames = e.frame(frames, count, rest[0], rest[1:end])
		rest = rest[end:]
	}
	switch {
	case frameMax.name == "":
		e.fail(0, "[FRAME MAX]", "missing; it must give the number of frames")
	case len(frameMax.args) == 1 && int(frameMax.args[0].Int32()) != count:
		e.fail(frameMax.line, frameMax.name, "is %d, but the text has %d frame(s)", frameMax.args[0].Int32(), count)
	case count > math.MaxUint16:
		e.fail(frameMax.line, frameMax.name, "more than %d frames", math.MaxUint16)
	}
	if len(e.images) > math.MaxInt16 {
		e.fail(0, "[IMAGE]", "more than %d different images", math.MaxInt16)
	}
	if len(e.errs) > 0 {
		return nil, e.errs
	}

	le := binary.LittleEndian
	out := le.AppendUint16(nil, uint16(count))
	out = le.AppendUint16(out, uint16(len(e.images)))
	for _, img := range e.images {
		out = e.appendString(out, img)
	}
	out = append(appendANIProps(out, globals), frames...)
	if !IsBinaryANI(out) {
		e.fail(0, "", "the animation does not fit the binary format")
		return nil, e.errs
	}
	return out, nil
}

func (e *aniEncoder) fail(line int, tag, format string, args ...any) {
	e.errs = append(e.errs, pvf.CompileError{Line: line, Token: tag, Message: fmt.Sprintf(format, args...)})
}

func (e *aniEncoder) sections(tokens []pvf.Token, lines []int) []aniSection {
	var secs []aniSection
	for i, t := range tokens {
		if t.Type == pvf.TokenSection {
			name, _ := e.st.Get(int(t.Value))
			s := aniSection{name: strings.ToUpper(strings.TrimSpace(name))}
			if len(secs) < len(lines) {
				s.line = lines[len(secs)]
			}
			secs = append(secs, s)
			continue
		}
		if len(secs) == 0 {
			if i == 0 {
				e.fail(0, "", "value before the first [tag]")
			}
			continue
		}
		last := &secs[len(secs)-1]
		last.args = append(last.args, t)
	}
	return secs
}

func aniFrameNumber(name string) (int, bool) {
	num, ok := strings.CutPrefix(name, "[FRAME")
	if !ok {
		return 0, false
	}
	n, err := strconv.ParseUint(strings.TrimSpace(strings.TrimSuffix(num, "]")), 10, 31)
	return int(n), err == nil
}

func (e *aniEncoder) globals(secs []aniSection) (props []aniProp, frameMax aniSection) {
	seen := make(map[string]bool)
	spectrum := make([][]byte, len(aniSpectrumTags))
	hasSpectrum := false
	for _, s := range secs {
		if seen[s.name] {
			e.fail(s.line, s.name, "appears more than once")
			continue
		}
		seen[s.name] = true
		if s.name == "[FRAME MAX]" {
			frameMax = s
			e.values(s, "h")
			continue
		}
		if tag, ok := aniGlobalTags[s.name]; ok {
			props = append(props, aniProp{tag.prop, e.values(s, tag.args)})
			continue
		}
		known := false
		for i, tag := range aniSpectrumTags {
			if tag.name == s.name {
				spectrum[i], known, hasSpectrum = e.values(s, tag.args), true, true
			}
		}
		if !known {
			e.fail(s.line, s.name, "is not a known animation tag before the first frame")
		}
	}
	if hasSpectrum {
		for _, tag := range aniSpectrumTags {
			if !seen[tag.name] {
				e.fail(0, tag.name, "missing; a spectrum needs all of its tags")
			}
		}
		props = append(props, aniProp{aniSpectrum, slices.Concat(spectrum...)})
	}
	return props, frameMax
}

func (e *aniEncoder) frame(out []byte, index int, head aniSection, secs []aniSection) []byte {
	if n, _ := aniFrameNumber(head.name); n != index {
		e.fail(head.line, head.name, "expected [FRAME%03d]; frames must be numbered in order", index)
	}
	if len(head.args) > 0 {
		e.fail(head.line, head.name, "takes no values")
	}
	var props []aniProp
	var boxes, pos []byte
	boxCount := 0
	image := []byte{0xFF, 0xFF}
	seen := make(map[string]bool)
	for _, s := range secs {
		if s.name == "[DAMAGE BOX]" || s.name == "[ATTACK BOX]" {
			id := uint16(aniDamageBox)
			if s.name == "[ATTACK BOX]" {
				id = aniAttackBox
			}
			if len(s.args) == 0 || len(s.args)%6 != 0 {
				e.fail(s.line, s.name, "needs 6 values per box, got %d", len(s.args))
				continue
			}
			for box := range slices.Chunk(s.args, 6) {
				boxes = binary.LittleEndian.AppendUint16(boxes, id)
				boxes = append(boxes, e.values(aniSection{s.name, box, s.line}, "iiiiii")...)
				boxCount++
			}
			continue
		}
		if seen[s.name] {
			e.fail(s.line, s.name, "appears more than once in %s", head.name)
			continue
		}
		seen[s.name] = true
		switch tag, ok := aniFrameTags[s.name]; {
		case s.name == "[IMAGE]":
			image = e.image(s)
		case s.name == "[IMAGE POS]":
			pos = e.values(s, "ii")
		case ok:
			props = append(props, aniProp{tag.prop, e.values(s, tag.args)})
		default:
			e.fail(s.line, s.name, "is not a known tag of an animation frame")
		}
	}
	for _, name := range []string{"[IMAGE]", "[IMAGE POS]"} {
		if !seen[name] {
			e.fail(head.line, head.name, "has no %s", name)
		}
	}
	if boxCount > math.MaxUint16 {
		e.fail(head.line, head.name, "has too many boxes")
	}
	out = binary.LittleEndian.AppendUint16(out, uint16(boxCount))
	return appendANIProps(slices.Concat(out, boxes, image, pos), props)
}

// image returns the table index and frame number of a picture. An empty path has only the index -1.
func (e *aniEncoder) image(s aniSection) []byte {
	if e.values(s, "th") == nil {
		return nil
	}
	path, _ := e.st.Get(int(s.args[0].Value))
	if path == "" {
		if s.args[1].Value != 0 {
			e.fail(s.line, s.name, "an empty path cannot have frame number %d; use 0", s.args[1].Value)
		}
		return []byte{0xFF, 0xFF}
	}
	i := slices.Index(e.images, path)
	if i < 0 {
		i = len(e.images)
		e.images = append(e.images, path)
	}
	out := binary.LittleEndian.AppendUint16(nil, uint16(i))
	return binary.LittleEndian.AppendUint16(out, uint16(s.args[1].Value))
}

// appendANIProps writes the properties in ascending order of their number, as most original files do.
func appendANIProps(out []byte, props []aniProp) []byte {
	slices.SortStableFunc(props, func(a, b aniProp) int { return cmp.Compare(a.id, b.id) })
	out = binary.LittleEndian.AppendUint16(out, uint16(len(props)))
	for _, p := range props {
		out = binary.LittleEndian.AppendUint16(out, uint16(p.id))
		out = append(out, p.data...)
	}
	return out
}

// values encodes the values of a section. It reports an error and returns nil when they do not match kinds.
func (e *aniEncoder) values(s aniSection, kinds string) []byte {
	args := s.args
	if kinds == "E" && len(args) > 0 {
		switch name, _ := e.enum(args[0], aniEffects); name {
		case aniEffectMono:
			kinds = "Ebbb"
		case aniEffectDistort:
			kinds = "Ess"
		}
	}
	if len(args) != len(kinds) {
		e.fail(s.line, s.name, "needs %d value(s), got %d", len(kinds), len(args))
		return nil
	}
	le := binary.LittleEndian
	out := []byte{}
	for i, t := range args {
		var problem string
		integer := func(lo, hi int64) int64 {
			v := int64(t.Int32())
			switch {
			case t.Type != pvf.TokenInt && t.Type != pvf.TokenIntEx:
				problem = "must be an integer"
			case v < lo || v > hi:
				problem = fmt.Sprintf("is %d, outside of %d to %d", v, lo, hi)
			}
			return v
		}
		name := func(names []string) {
			v, ok := e.enum(t, names)
			if !ok {
				known := slices.DeleteFunc(slices.Clone(names), func(s string) bool { return s == "" })
				problem = "must be one of `" + strings.Join(known, "`, `") + "`"
			}
			out = le.AppendUint16(out, uint16(v))
		}
		switch kinds[i] {
		case 'f':
			out = append(out, byte(integer(0, 1)))
		case 'b':
			out = append(out, byte(integer(0, math.MaxUint8)))
		case 'h':
			out = le.AppendUint16(out, uint16(integer(0, math.MaxUint16)))
		case 's':
			out = le.AppendUint16(out, uint16(integer(math.MinInt16, math.MaxInt16)))
		case 'i':
			out = le.AppendUint32(out, uint32(integer(math.MinInt32, math.MaxInt32)))
		case 'r':
			v := t.Float32()
			if t.Type != pvf.TokenFloat {
				v = float32(integer(math.MinInt32, math.MaxInt32))
				if problem != "" {
					problem = "must be a number"
				}
			}
			if f := float64(v); math.IsNaN(f) || math.IsInf(f, 0) {
				problem = "must be a finite number"
			}
			out = le.AppendUint32(out, math.Float32bits(v))
		case 't':
			str, _ := e.st.Get(int(t.Value))
			if t.Type != pvf.TokenString {
				problem = "must be a `string`"
			} else {
				problem = e.stringProblem(str)
				out = e.appendString(out, str)
			}
		case 'E', 'S':
			name(aniEffects)
		case 'D':
			name(aniDamageTypes)
		case 'F':
			name(aniFlipTypes)
		}
		if problem != "" {
			e.fail(s.line, s.name, "value %d %s", i+1, problem)
			return nil
		}
	}
	return out
}

func (e *aniEncoder) enum(t pvf.Token, names []string) (int, bool) {
	s, _ := e.st.Get(int(t.Value))
	if t.Type != pvf.TokenString || s == "" {
		return 0, false
	}
	i := slices.Index(names, strings.ToUpper(s))
	return max(i, 0), i >= 0
}

func (e *aniEncoder) stringProblem(s string) string {
	raw, err := pvf.EncodeTextStrict(s, e.enc)
	back, _ := pvf.DecodeText(raw, e.enc)
	switch {
	case strings.ContainsFunc(s, unicode.IsControl):
		return "contains a line break or control character"
	case err != nil || back != s || strings.ContainsRune(s, unicode.ReplacementChar):
		return fmt.Sprintf("(%q) cannot be encoded as %s", s, e.enc)
	case len(raw) > aniMaxPathBytes:
		return fmt.Sprintf("is longer than %d bytes", aniMaxPathBytes)
	}
	return ""
}

func (e *aniEncoder) appendString(out []byte, s string) []byte {
	raw, _ := pvf.EncodeTextStrict(s, e.enc)
	return append(binary.LittleEndian.AppendUint32(out, uint32(len(raw))), raw...)
}

// aniSectionLines returns the line of every [tag], skipping quoted strings and comments.
func aniSectionLines(text string) []int {
	var lines []int
	line := 1
	text = strings.ReplaceAll(text, "\r\n", "\n")
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case c == '\n' || c == '\r':
			line++
		case c == '`':
			end := strings.IndexByte(text[i+1:], '`')
			if end < 0 {
				return lines
			}
			line += strings.Count(text[i+1:i+1+end], "\n")
			i += end + 1
		case c == '/' && strings.HasPrefix(text[i:], "//"):
			for i+1 < len(text) && text[i+1] != '\n' && text[i+1] != '\r' {
				i++
			}
		case c == '[':
			lines = append(lines, line)
			for i+1 < len(text) && text[i] != ']' && text[i+1] != '\n' {
				i++
			}
		}
	}
	return lines
}
