package pvf

import (
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func openNkpiSample(t *testing.T) *Archive {
	t.Helper()
	a, err := Open(writeNkpi(t, nkpiSample), OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() })
	return a
}

func compileFor(t *testing.T, st *StringTable, text string) []byte {
	t.Helper()
	data, errs := Compile("#PVF_File\r\n"+text, st, false)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	return data
}

// repackNkpiChecked saves a with the overrides, verifies the result and opens it.
func repackNkpiChecked(t *testing.T, a *Archive, opts RepackOptions) *Archive {
	t.Helper()
	p := filepath.Join(t.TempDir(), "out.pvf")
	if err := a.Repack(p, opts); err != nil {
		t.Fatal(err)
	}
	out, err := Open(p, OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { out.Close() })
	if err := out.CheckRepacked(a, opts); err != nil {
		t.Fatal(err)
	}
	return out
}

func decompiled(t *testing.T, a *Archive, p string) string {
	t.Helper()
	raw, err := a.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 {
		return ""
	}
	text, err := Decompile(raw, a.StringTable(), a.StringView())
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func nkpiNameList(t *testing.T, a *Archive) []string {
	t.Helper()
	s, err := a.nkpiSections()
	if err != nil {
		t.Fatal(err)
	}
	h, err := parseNkpiHash(s.hash)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, ref := range h.names {
		s, _ := a.stringTable.Get(int(a.nkpi.stringIndex(ref)))
		out = append(out, s)
	}
	return out
}

func TestNkpiRepackWithoutChanges(t *testing.T) {
	p := writeNkpi(t, nkpiSample)
	a, err := Open(p, OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	out := repackNkpiChecked(t, a, RepackOptions{})
	want, _ := os.ReadFile(p)
	got, _ := os.ReadFile(out.FilePath())
	if string(got) != string(want) {
		t.Error("the archive changed although nothing was edited")
	}
}

func TestNkpiRepack(t *testing.T) {
	a := openNkpiSample(t)
	st := a.StringTable().Clone()
	const weapon, fresh, deep = "equipment/weapon/a.equ", "equipment/c.equ", "etc/new/dir/a.equ"
	opts := RepackOptions{StringTable: st, Overrides: []FileOverride{
		{Path: weapon, Data: compileFor(t, st, "[name]\r\n`全新的名字😀`\r\n[grade]\r\n-7\t1.5\t{3=9}\r\n{6=`(DOWN)`}\r\n{8=`,`}\r\n")},
		{Path: fresh, Data: compileFor(t, st, "[name]\r\n`plain`\r\n`全新的名字😀`\r\n")},
		{Path: deep, Data: compileFor(t, st, "[new tag]\r\n1\r\n")},
		{Path: "etc/empty.etc"},
		{Path: "equipment/weapon/b.equ", Data: []byte{0xB0, 0xD0}},
	}}
	if _, err := st.Intern("staged, but not used"); err != nil {
		t.Fatal(err)
	}
	out := repackNkpiChecked(t, a, opts)

	if out.FileCount() != a.FileCount()+3 {
		t.Errorf("%d files", out.FileCount())
	}
	for _, ov := range opts.Overrides {
		want := ""
		if len(ov.Data) > 2 {
			want, _ = Decompile(ov.Data, st, nil)
		}
		if got := decompiled(t, out, ov.Path); got != want {
			t.Errorf("%s: got %q, want %q", ov.Path, got, want)
		}
	}
	if out.StringTable().Lookup("staged, but not used") >= 0 {
		t.Error("an unused string was stored")
	}

	// The new file joins the existing directory, whose name has a capital, and shares the name of a
	// file elsewhere.
	names := nkpiNameList(t, out)
	want := []string{"Equipment", "Equipment.lst", "a.equ", "b.equ", "c.equ", "empty.etc", "equipment/weapon", "etc", "etc/new/dir"}
	want = append(want, "a.xui", "ui", "n_string.lst")
	slices.SortFunc(want, compareUTF16)
	if !slices.Equal(names, want) {
		t.Errorf("name list %q\nwant %q", names, want)
	}

	// Save the result once more.
	st2 := out.StringTable().Clone()
	again := repackNkpiChecked(t, out, RepackOptions{StringTable: st2, Overrides: []FileOverride{
		{Path: deep, Data: compileFor(t, st2, "[new tag]\r\n`second`\r\n")},
	}})
	if got := decompiled(t, again, deep); !strings.Contains(got, "`second`") {
		t.Errorf("second save: %q", got)
	}
	if got, want := decompiled(t, again, weapon), decompiled(t, out, weapon); got != want {
		t.Errorf("second save changed %s: %q", weapon, got)
	}
}

func TestNkpiRepackSplitsGroups(t *testing.T) {
	a := openNkpiSample(t)
	st := a.StringTable().Clone()
	rnd := rand.New(rand.NewPCG(1, 2))
	var ovs []FileOverride
	for i := range 60 {
		var sb strings.Builder
		for range 1000 {
			fmt.Fprintf(&sb, "%d\t", rnd.Int32())
		}
		ovs = append(ovs, FileOverride{Path: fmt.Sprintf("etc/f%02d.etc", 59-i), Data: compileFor(t, st, sb.String())})
	}
	out := repackNkpiChecked(t, a, RepackOptions{StringTable: st, Overrides: ovs})
	old := len(a.nkpi.groups)
	if n := len(out.nkpi.groups) - old; n != 5 { // 300,000 bytes; a group is closed after 14 files
		t.Errorf("%d new groups", n)
	}
	for _, e := range out.entryList {
		if int(e.nkpi.group) >= old && e.nkpi.offset >= nkpiGroupSize {
			t.Errorf("%s starts at %d", e.Path, e.nkpi.offset)
		}
	}
}

func TestNkpiRefusesWhatItCannotStore(t *testing.T) {
	a := openNkpiSample(t)
	st := a.StringTable().Clone()
	script := compileFor(t, st, "[name]\r\n`x`\r\n")
	link := compileFor(t, st, "<1::key`x`>\r\n")
	for name, ov := range map[string]FileOverride{
		"delete":          {Path: "equipment/weapon/a.equ", Deleted: true},
		"text file":       {Path: "ui/a.xui", Data: []byte("<a/>")},
		"script as text":  {Path: "ui/a.xui", Data: script},
		"new text file":   {Path: "ui/b.lua", Data: []byte("x")},
		"plain text":      {Path: "etc/x.nut", Data: []byte("x")},
		"root file":       {Path: "new.lst", Data: script},
		"non-ASCII name":  {Path: "etc/武器.equ", Data: script},
		"string link":     {Path: "etc/x.etc", Data: link},
		"unknown type":    {Path: "etc/x.etc", Data: []byte{0xB0, 0xD0, 0x84, 0, 0, 0, 0}},
		"trailing bytes":  {Path: "etc/x.etc", Data: append(slices.Clone(script), 1)},
		"missing string":  {Path: "etc/x.etc", Data: []byte{0xB0, 0xD0, 7, 0xFE, 0xFF, 0xFF, 0xFF}},
		"string past end": {Path: "etc/x.etc", Data: []byte{0xB0, 0xD0, 7, 0xFF, 0xFF, 0, 0}},
	} {
		p := filepath.Join(t.TempDir(), "out.pvf")
		if err := a.Repack(p, RepackOptions{StringTable: st, Overrides: []FileOverride{ov}}); err == nil {
			t.Errorf("%s: accepted", name)
		} else if check := a.CheckOverride(ov); check == nil && !strings.Contains(name, "string") {
			t.Errorf("%s: CheckOverride accepts what Repack refuses: %v", name, err)
		}
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s: left a file behind", name)
		}
	}
	if err := a.Repack(a.FilePath(), RepackOptions{AllowOverwrite: true}); !errors.Is(err, ErrNkpiLimit) {
		t.Errorf("overwriting the source: %v", err)
	}
}

func TestNkpiNoticesChangedSource(t *testing.T) {
	a := openNkpiSample(t)
	raw, err := os.ReadFile(a.FilePath())
	if err != nil {
		t.Fatal(err)
	}
	raw[nkpiHeaderLen+16]++ // the size of the first file
	if err := os.WriteFile(a.FilePath(), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := a.Repack(filepath.Join(t.TempDir(), "out.pvf"), RepackOptions{}); err == nil || !strings.Contains(err.Error(), "changed on disk") {
		t.Errorf("got %v", err)
	}
}

// TestNkpiCheckFindsDamage damages one section of a saved archive at a time.
func TestNkpiCheckFindsDamage(t *testing.T) {
	a := openNkpiSample(t)
	st := a.StringTable().Clone()
	opts := RepackOptions{StringTable: st, Overrides: []FileOverride{
		{Path: "equipment/weapon/a.equ", Data: compileFor(t, st, "[name]\r\n`x`\r\n")},
		{Path: "etc/n.etc", Data: compileFor(t, st, "1\r\n")},
	}}
	out := repackNkpiChecked(t, a, opts)
	good, err := os.ReadFile(out.FilePath())
	if err != nil {
		t.Fatal(err)
	}
	s, err := out.nkpiSections()
	if err != nil {
		t.Fatal(err)
	}
	hashAt := nkpiHeaderLen + len(s.table)
	namesAt := hashAt + len(s.hash)
	swap := func(raw []byte, x, y int) {
		for i := range 4 {
			raw[x+i], raw[y+i] = raw[y+i], raw[x+i]
		}
	}
	// recrypt changes the plain hash section.
	recrypt := func(raw []byte, change func([]byte)) {
		h := raw[hashAt:namesAt]
		nkpiCrypt("hash", nkpiDataSalt, h)
		change(h)
		nkpiCrypt("hash", nkpiDataSalt, h)
	}
	for name, damage := range map[string]func([]byte){
		"unknown header field": func(raw []byte) { raw[10]++ },
		"unknown string bytes": func(raw []byte) { raw[namesAt]++ },
		"row of another file":  func(raw []byte) { swap(raw, nkpiHeaderLen+2*nkpiFileLen+8, nkpiHeaderLen+4*nkpiFileLen+8) },
		"hash of a file":       func(raw []byte) { recrypt(raw, func(h []byte) { swap(h, 4, 12) }) },
		"order of the names":   func(raw []byte) { recrypt(raw, func(h []byte) { swap(h, len(h)-4, len(h)-8) }) },
		"number of names": func(raw []byte) {
			recrypt(raw, func(h []byte) {
				at := 4 + 8*int(binary.LittleEndian.Uint32(h))
				binary.LittleEndian.PutUint32(h[at:], binary.LittleEndian.Uint32(h[at:])-1)
			})
		},
	} {
		raw := slices.Clone(good)
		damage(raw)
		p := filepath.Join(t.TempDir(), "bad.pvf")
		if err := os.WriteFile(p, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		bad, err := Open(p, OpenOptions{})
		if err != nil {
			t.Logf("%s: refused to open: %v", name, err)
			continue
		}
		if err := bad.CheckRepacked(a, opts); err == nil {
			t.Errorf("%s: not noticed", name)
		} else {
			t.Logf("%s: %v", name, err)
		}
		bad.Close()
	}

	// The same archive with other content staged.
	st2 := a.StringTable().Clone()
	other := RepackOptions{StringTable: st2, Overrides: []FileOverride{
		{Path: "equipment/weapon/a.equ", Data: compileFor(t, st2, "[name]\r\n`y`\r\n")}, opts.Overrides[1],
	}}
	if err := out.CheckRepacked(a, other); err == nil {
		t.Error("different content not noticed")
	}
}

func TestCompareUTF16(t *testing.T) {
	want := []string{"", "A", "a", "a/b", "中", "😀", "\uFF01"}
	got := slices.Clone(want)
	slices.Reverse(got)
	slices.SortFunc(got, compareUTF16)
	if !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
}

// PVFFORGE_TEST_NKPI names a real NKPI Script.pvf.
func TestRealNkpiRepack(t *testing.T) {
	p := os.Getenv("PVFFORGE_TEST_NKPI")
	if p == "" {
		t.Skip("PVFFORGE_TEST_NKPI is not set")
	}
	a, err := Open(p, OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	st := a.StringTable().Clone()

	// Every 400th script gets a new line; the rest of its text is compiled again from scratch.
	overrides := map[string]FileOverride{}
	for i := 0; i < len(a.entryList); i += 400 {
		e := a.entryList[i]
		raw, err := a.ReadEntry(e)
		if err != nil {
			t.Fatal(err)
		}
		if !IsBinaryScript(raw) {
			continue
		}
		tokens, _ := DecodeTokens(raw)
		for _, s := range []string{fmt.Sprintf("ascii %d", i), fmt.Sprintf("中文 %d", i%7)} {
			idx, err := st.Intern(s)
			if err != nil {
				t.Fatal(err)
			}
			tokens = append(tokens, Token{Type: TokenString, Value: uint32(idx)})
		}
		overrides[e.Path] = FileOverride{Path: e.Path, Data: EncodeTokens(tokens)}
		if i%2000 == 0 && isPrintableASCII(e.Path) && strings.Contains(e.Path, "/") {
			for _, p := range []string{"etc/pvfforge/" + filepath.Base(e.Path), filepath.Dir(e.Path) + "/pvfforge.new"} {
				if !a.Has(p) {
					overrides[p] = FileOverride{Path: p, Data: raw}
				}
			}
		}
	}
	opts := RepackOptions{StringTable: st, Overrides: slices.Collect(maps.Values(overrides))}
	out := repackNkpiChecked(t, a, opts)
	t.Logf("%d edits, %d new files, %d new groups, %d new strings", len(overrides), out.FileCount()-a.FileCount(),
		len(out.nkpi.groups)-len(a.nkpi.groups), out.StringTable().Count()-a.StringTable().Count())
	if keep := os.Getenv("PVFFORGE_KEEP_OUTPUT"); keep != "" {
		if err := copyFile(out.FilePath(), keep); err != nil {
			t.Fatal(err)
		}
	}
}
