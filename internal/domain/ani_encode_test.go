package domain

import (
	"bytes"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"pvfforge/internal/pvf"
)

func mustCompileANI(t *testing.T, text string) []byte {
	t.Helper()
	raw, errs := CompileANI(text, pvf.EncodingTW)
	if len(errs) > 0 {
		t.Fatalf("%v\n%s", errs, text)
	}
	return raw
}

func TestCompileANI(t *testing.T) {
	want := le(
		u16(2), u16(2), "Map/a.img", "sprite/b%04d.img",
		u16(2), u16(0), u8(1), u16(1), u8(0),
		u16(3), u16(15), i32(1), i32(2), i32(3), i32(4), i32(5), i32(6), u16(14), i32(-1), i32(-2), i32(-3), i32(7), i32(8), i32(9),
		u16(14), i32(0), i32(0), i32(0), i32(1), i32(1), i32(1),
		i16(0), u16(12), i32(-91), i32(-112),
		u16(4), u16(7), f32(1), f32(0.5), u16(9), u8(255), u8(128), u8(0), u8(64), u16(11), u16(2), u16(12), i32(150),
		u16(0), i16(1), u16(0), i32(5), i32(6), u16(0),
	)
	// Tags in any order and with plain line feeds; the properties are stored by number.
	text := "\ufeff#PVF_File\n[SHADOW]\n0\n[LOOP]\n1\n[FRAME MAX]\n2\n" +
		"[FRAME000]\n[IMAGE]\n`Map/a.img`\n12\n[IMAGE POS]\n-91 -112\n[DELAY]\n150 // ms\n[GRAPHIC EFFECT]\n`lineardodge`\n" +
		"[RGBA]\n255 128 0 64\n[IMAGE RATE]\n1 0.5\n" +
		"[ATTACK BOX]\n1 2 3 4 5 6\n[DAMAGE BOX]\n-1 -2 -3 7 8 9\n0 0 0 1 1 1\n" +
		"[FRAME001]\n[IMAGE]\n`sprite/b%04d.img` 0\n[IMAGE POS]\n5 6\n"
	if got := mustCompileANI(t, text); !bytes.Equal(got, want) {
		t.Errorf("got  %x\nwant %x", got, want)
	}
	if got := mustCompileANI(t, "[FRAME MAX]\n0\n"); !bytes.Equal(got, make([]byte, 6)) {
		t.Errorf("no frames: %x", got)
	}
}

func TestCompileANIRoundTrip(t *testing.T) {
	raw := bytes.Clone(fullBinaryANI())
	a, err := ParseANI(raw, nil, nil, pvf.EncodingTW)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.TextLoss(), "twice") {
		t.Errorf("repeated delay: loss %q", a.TextLoss())
	}
	b, err := ParseANI(mustCompileANI(t, DecompileANI(a)), nil, nil, pvf.EncodingTW)
	if err != nil {
		t.Fatal(err)
	}
	if b.TextLoss() != "" {
		t.Errorf("loss %q", b.TextLoss())
	}
	b.textLoss = a.textLoss
	if !reflect.DeepEqual(a, b) {
		t.Errorf("got %+v\nwant %+v", b, a)
	}
}

func TestANITextLoss(t *testing.T) {
	frame := func(props ...any) []byte {
		return le(append([]any{u16(1), u16(1), "a.img", u16(0), u16(0), i16(0), u16(0), i32(0), i32(0)}, props...)...)
	}
	for name, c := range map[string]struct {
		raw  []byte
		want string
	}{
		"none":     {frame(u16(1), u16(12), i32(80)), ""},
		"order":    {frame(u16(2), u16(12), i32(80), u16(10), u8(1)), ""},
		"twice":    {frame(u16(2), u16(23), i32(1), u16(23), i32(2)), "twice"},
		"flag":     {frame(u16(1), u16(10), u8(2)), "0/1 flag"},
		"enum":     {frame(u16(1), u16(24), u16(9)), "unknown value 9"},
		"trailing": {frame(u16(0), u8(0)), "1 stray"},
		"quirk":    {frame(), "standard format"},
		"backtick": {frame(u16(1), u16(16), "a`b"), "cannot be written"},
		"unused":   {le(u16(1), u16(1), "a.img", u16(0), u16(0), i16(-1), i32(0), i32(0), u16(0)), "1 listed image"},
	} {
		a, err := ParseANI(c.raw, nil, nil, pvf.EncodingTW)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got := a.TextLoss(); (got == "") != (c.want == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: loss %q, want %q", name, got, c.want)
		}
	}
}

func TestCompileANIErrors(t *testing.T) {
	const head = "#PVF_File\n\n[LOOP]\n1\n[FRAME MAX]\n1\n\n[FRAME000]\n"
	const image = "[IMAGE]\n`a.img` 0\n[IMAGE POS]\n0 0\n"
	for name, c := range map[string]struct {
		text, want string
		line       int
	}{
		"empty":           {"", "[FRAME MAX]", 0},
		"syntax":          {head + image + "[DELAY]\nabc\n", "unknown token", 14},
		"unknown tag":     {head + image + "[DELAYS]\n1\n", "not a known tag", 13},
		"unknown global":  {"[NAME]\n`x`\n[FRAME MAX]\n0\n", "not a known animation tag", 1},
		"closing tag":     {head + image + "[/FRAME000]\n", "not a known tag", 13},
		"missing value":   {head + image + "[DELAY]\n[RGBA]\n1 2 3 4\n", "needs 1 value(s), got 0", 13},
		"extra value":     {head + image + "[DELAY]\n1 2\n", "needs 1 value(s), got 2", 13},
		"short box":       {head + image + "[DAMAGE BOX]\n1 2 3 4 5\n", "6 values", 13},
		"range":           {head + image + "[RGBA]\n1 2 3 256\n", "value 4 is 256", 13},
		"negative index":  {head + "[IMAGE]\n`a.img` -1\n[IMAGE POS]\n0 0\n", "value 2 is -1", 9},
		"no frame number": {head + "[IMAGE]\n`a.img`\n[IMAGE POS]\n0 0\n", "needs 2 value(s)", 9},
		"no image":        {head + "[IMAGE POS]\n0 0\n", "has no [IMAGE]", 8},
		"no position":     {head + "[IMAGE]\n`a.img` 0\n", "has no [IMAGE POS]", 8},
		"blank index":     {head + "[IMAGE]\n`` 3\n[IMAGE POS]\n0 0\n", "empty path", 9},
		"type":            {head + image + "[DELAY]\n`1`\n", "must be an integer", 13},
		"float":           {head + image + "[DELAY]\n1.5\n", "must be an integer", 13},
		"effect":          {head + image + "[GRAPHIC EFFECT]\n`GLOW`\n", "`LINEARDODGE`", 13},
		"effect values":   {head + image + "[GRAPHIC EFFECT]\n`MONOCHROME`\n1 2\n", "needs 4 value(s), got 3", 13},
		"twice":           {head + image + "[DELAY]\n1\n[DELAY]\n2\n", "more than once", 15},
		"frame max":       {strings.Replace(head, "1\n\n", "2\n\n", 1) + image, "has 1 frame(s)", 5},
		"frame order":     {strings.Replace(head, "E000", "E001", 1) + image, "expected [FRAME000]", 8},
		"no frame max":    {"[FRAME000]\n" + image, "missing", 0},
		"spectrum":        {"[SPECTRUM]\n1\n[FRAME MAX]\n0\n", "a spectrum needs all", 0},
		"encoding":        {head + "[IMAGE]\n`\U0001F600.img` 0\n[IMAGE POS]\n0 0\n", "cannot be encoded", 9},
		"stray value":     {"5\n[FRAME MAX]\n0\n", "before the first", 0},
		"line break":      {head + "[IMAGE]\n`a\nb` 0\n[IMAGE POS]\n0 0\n", "line break", 9},
	} {
		raw, errs := CompileANI(c.text, pvf.EncodingTW)
		if raw != nil || len(errs) == 0 {
			t.Errorf("%s: accepted", name)
			continue
		}
		if !slices.ContainsFunc(errs, func(e pvf.CompileError) bool {
			return e.Line == c.line && strings.Contains(e.Token+" "+e.Message, c.want)
		}) {
			t.Errorf("%s: %+v, want %q in line %d", name, errs, c.want, c.line)
		}
	}
}

// TestRealANIEncodeCorpus encodes the text of every animation of a real PVF again.
func TestRealANIEncodeCorpus(t *testing.T) {
	arc := openRealPVF(t)
	var mu sync.Mutex
	count := make(map[string]int)
	failed := 0
	fail := func(format string, args ...any) {
		if failed++; failed <= 20 {
			t.Errorf(format, args...)
		}
	}
	forEachFile(t, arc, ".ani", func(path string, raw []byte) {
		a, err := ParseANI(raw, arc.StringTable(), arc.StringView(), arc.Encoding())
		if err != nil || len(raw) == 0 {
			return
		}
		text, kind := DecompileANI(a), "binary"
		if pvf.IsBinaryScript(raw) {
			kind = "script"
			if text, err = pvf.Decompile(raw, arc.StringTable(), arc.StringView()); err != nil {
				t.Errorf("%s: %v", path, err)
			}
		}
		out, errs := CompileANI(text, arc.Encoding())
		var b *ANIAnimation
		if len(errs) == 0 {
			b, err = ParseANI(out, nil, nil, arc.Encoding())
		}
		mu.Lock()
		defer mu.Unlock()
		count[kind]++
		if a.TextLoss() != "" {
			count[kind+", read-only: "+lossKind(a.TextLoss())]++
			return
		}
		if len(errs) > 0 || err != nil {
			fail("%s: %v %v", path, errs, err)
			return
		}
		b.RawIsBinary = a.RawIsBinary
		if !reflect.DeepEqual(a, b) {
			fail("%s: the animation changed\n got %+v\nwant %+v", path, b, a)
		}
		switch {
		case kind == "script":
		case bytes.Equal(raw, out):
			count["binary, identical bytes"]++
		case len(raw) == len(out) && sameBytes(raw, out):
			count["binary, other property order"]++
		default:
			fail("%s: the bytes differ by more than their order", path)
		}
	})
	for _, k := range sortedCounts(count) {
		t.Logf("%7d %s", count[k], k)
	}
}

func lossKind(loss string) string {
	for _, k := range []string{"twice", "stray", "deviates", "not used", "without a name", "0/1 flag", "unknown value"} {
		if strings.Contains(loss, k) {
			return k
		}
	}
	return loss
}

func sameBytes(a, b []byte) bool {
	var n [256]int
	for i := range a {
		n[a[i]]++
		n[b[i]]--
	}
	return n == [256]int{}
}

func sortedCounts(m map[string]int) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
