package pvf

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
)

type nkpiRawToken struct {
	kind  byte
	value uint32
}

type nkpiTestFile struct {
	path   string
	kind   uint32
	tokens []any // int, float32, nkpiRawToken, or a string with the token type as its first byte
	text   string
}

func utf16Bytes(s string) []byte {
	var out []byte
	for _, u := range utf16.Encode([]rune(s)) {
		out = binary.LittleEndian.AppendUint16(out, u)
	}
	return out
}

// writeNkpi builds a container with two files per group. Extra strings shift the positions of the
// others without changing the content of the files.
func writeNkpi(t *testing.T, files []nkpiTestFile, extra ...string) string {
	t.Helper()
	return writeNkpiWithKeys(t, nkpiNewKeys, files, extra...)
}

func writeNkpiWithKeys(t *testing.T, keys nkpiKeyset, files []nkpiTestFile, extra ...string) string {
	t.Helper()
	le := binary.LittleEndian
	var ascii, wide []byte
	refs := map[string]uint32{}
	intern := func(s string) uint32 {
		if ref, ok := refs[s]; ok {
			return ref
		}
		if strings.ContainsFunc(s, func(r rune) bool { return r > 127 }) {
			refs[s] = uint32(len(wide)/2)*2 + 1
			wide = append(append(wide, utf16Bytes(s)...), 0, 0)
		} else {
			refs[s] = uint32(len(ascii)) * 2
			ascii = append(append(ascii, s...), 0)
		}
		return refs[s]
	}
	for _, s := range extra {
		intern(s)
	}
	pack := func(b []byte) []byte {
		var buf bytes.Buffer
		w := zlib.NewWriter(&buf)
		_, _ = w.Write(b)
		_ = w.Close()
		return buf.Bytes()
	}

	hash := nkpiHashLists{}
	named := map[string]bool{}
	var table, groups, body, group []byte
	count := 0
	flush := func() {
		packed := pack(group)
		keys.crypt(keys.body, nkpiDataSalt, packed)
		body = append(body, packed...)
		groups = le.AppendUint32(le.AppendUint32(groups, uint32(len(body))), uint32(len(group)))
		group = nil
		count++
	}
	for i, f := range files {
		var raw []byte
		for _, tok := range f.tokens {
			switch v := tok.(type) {
			case int:
				raw = le.AppendUint32(append(raw, 0), uint32(v))
			case nkpiRawToken:
				raw = le.AppendUint32(append(raw, v.kind), v.value)
			case string:
				raw = le.AppendUint32(append(raw, v[0]), intern(v[1:]))
			}
		}
		if f.kind == nkpiText {
			raw = append(utf16Bytes(f.text), 0, 0)
		}
		dir, name := path.Split(f.path)
		dirRef := uint32(0xFFFFFFFF)
		if dir != "" {
			dirRef = intern(strings.TrimSuffix(dir, "/"))
		}
		named[name] = true
		if dir != "" {
			named[strings.TrimSuffix(dir, "/")] = true
		}
		hash.files = append(hash.files, intern(name), dirRef)
		for _, v := range []uint32{intern(name), dirRef, uint32(count), uint32(len(group)), uint32(len(raw)), f.kind} {
			table = le.AppendUint32(table, v)
		}
		group = append(group, raw...)
		if i%2 == 1 || i == len(files)-1 {
			flush()
		}
	}
	keys.crypt(keys.grpi, nkpiDataSalt, groups)

	names := []byte("unknown!")
	for i, p := range []nkpiStrings{keys.ascii, keys.wide} {
		data := [][]byte{ascii, wide}[i]
		packed := pack(data)
		names = le.AppendUint32(names, uint32(len(packed))^p.mask)
		names = le.AppendUint32(names, uint32(len(data))^uint32(len(packed)))
		keys.crypt(p.key, nkpiStringSalt, packed)
		names = append(names, packed...)
	}

	for _, s := range slices.SortedFunc(maps.Keys(named), compareUTF16) {
		hash.names = append(hash.names, refs[s])
	}
	rawHash := hash.encode()
	keys.crypt(keys.hash, nkpiDataSalt, rawHash)
	header := make([]byte, nkpiHeaderLen)
	copy(header, "nkpi header with bytes unknown")
	for off, v := range map[int]int{24: len(files), 32: len(body), 36: count, 40: len(rawHash), 44: len(names)} {
		le.PutUint32(header[off:], uint32(v))
	}
	keys.crypt(keys.head, nkpiDataSalt, header)
	wantMagic := nkpiMagic
	if keys.head == nkpiOldKeys.head {
		wantMagic = oldNkpiMagic
	}
	if !bytes.Equal(header[:4], wantMagic) {
		t.Fatalf("encrypted signature is % x, real files have % x", header[:4], wantMagic)
	}

	out := filepath.Join(t.TempDir(), "Script.pvf")
	if err := os.WriteFile(out, bytes.Join([][]byte{header, table, rawHash, names, groups, body}, nil), 0o644); err != nil {
		t.Fatal(err)
	}
	return out
}

var nkpiSample = []nkpiTestFile{
	{path: "Equipment/Equipment.lst", kind: nkpiScript, tokens: []any{100, "\x06weapon/a.equ", 101, "\x06weapon/b.equ"}},
	{path: "equipment/weapon/a.equ", kind: nkpiScript, tokens: []any{"\x03[name]", "\x06时空主宰者项链", "\x03[grade]", 76, "\x05(UP)", "\x07,"}},
	{path: "equipment/weapon/b.equ", kind: nkpiScript, tokens: []any{"\x03[name]", "\x06plain"}},
	{path: "n_string.lst", kind: nkpiScript},
	{path: "ui/a.xui", kind: nkpiText, text: "<a>窗口</a>"},
}

// TestNkpiSampleFile keeps the sample that tests of other packages open in step with the writer above.
// PVFFORGE_UPDATE_SAMPLE=1 writes it again.
func TestNkpiSampleFile(t *testing.T) {
	if os.Getenv("PVFFORGE_UPDATE_SAMPLE") != "" {
		if err := copyFile(writeNkpi(t, nkpiSample), "testdata/nkpi.bin"); err != nil {
			t.Fatal(err)
		}
	}
	a, err := Open("testdata/nkpi.bin", OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if a.FileCount() != len(nkpiSample) {
		t.Errorf("%d files, want %d", a.FileCount(), len(nkpiSample))
	}
}

func TestNkpiReadsAsLegacy(t *testing.T) {
	a, err := Open(writeNkpi(t, nkpiSample), OpenOptions{Encoding: EncodingTW})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if a.Format() != FormatNewNkpi || a.Encoding() != EncodingUTF8 || a.FileCount() != len(nkpiSample) {
		t.Fatalf("format %s, encoding %s, %d files", a.Format(), a.Encoding(), a.FileCount())
	}
	read := func(p string) []byte {
		t.Helper()
		raw, err := a.ReadFile(p)
		if err != nil {
			t.Fatalf("read %s: %v", p, err)
		}
		if e, _ := a.Entry(p); e.DataLen != len(raw) {
			t.Errorf("%s: entry says %d bytes, got %d", p, e.DataLen, len(raw))
		}
		return raw
	}

	text, err := Decompile(read("equipment/weapon/a.equ"), a.StringTable(), a.StringView())
	if err != nil {
		t.Fatal(err)
	}
	want := "#PVF_File\r\n\r\n[name]\r\n`时空主宰者项链`\r\n\r\n[grade]\r\n76\t{6=`(UP)`}\r\n{8=`,`}\r\n\r\n"
	if text != want {
		t.Errorf("got %q\nwant %q", text, want)
	}
	entries, err := ParseLst(read("equipment/equipment.lst"), "equipment/equipment.lst", a.StringTable(), a.Encoding())
	if err != nil || len(entries) != 2 || entries[1].Code != 101 || entries[1].FullPath != "equipment/weapon/b.equ" {
		t.Errorf("lst: %+v, %v", entries, err)
	}
	if got := string(read("ui/a.xui")); got != "<a>窗口</a>" {
		t.Errorf("text file: %q", got)
	}
	read("n_string.lst")
}

func TestNkpiChecksumIgnoresStringPositions(t *testing.T) {
	sums := func(extra ...string) map[string]uint32 {
		a, err := Open(writeNkpi(t, nkpiSample, extra...), OpenOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		out := map[string]uint32{}
		for _, e := range a.Entries() {
			out[e.Path] = e.Checksum
		}
		return out
	}
	a, b := sums(), sums("shift", "移位")
	for p, sum := range a {
		if b[p] != sum {
			t.Errorf("%s: checksum depends on string positions", p)
		}
	}
	if a["equipment/weapon/a.equ"] == a["equipment/weapon/b.equ"] {
		t.Error("different scripts share a checksum")
	}
}

func TestNkpiRejectsDamagedFiles(t *testing.T) {
	good, err := os.ReadFile(writeNkpi(t, nkpiSample))
	if err != nil {
		t.Fatal(err)
	}
	flipped := bytes.Clone(good)
	flipped[len(flipped)-3] ^= 0xFF
	for name, data := range map[string][]byte{"truncated": good[:len(good)-10], "header only": good[:nkpiHeaderLen], "flipped byte": flipped} {
		p := filepath.Join(t.TempDir(), "Script.pvf")
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		if a, err := Open(p, OpenOptions{}); err == nil {
			a.Close()
			t.Errorf("%s: opened", name)
		}
	}
}

func TestStringTableCloneIsIndependent(t *testing.T) {
	base := newBaseStringTable([]StringEntry{{Index: 0, Text: "a"}, {Index: 1, Text: "b"}}, EncodingUTF8)
	x, y := base.Clone(), base.Clone()
	xi, _ := x.Intern("x")
	yi, _ := y.Intern("y")
	z := x.Clone()
	zi, _ := z.Intern("z")
	if xi != 2 || yi != 2 || zi != 3 || base.Count() != 2 || x.Count() != 3 {
		t.Fatalf("indexes %d %d %d, counts %d %d", xi, yi, zi, base.Count(), x.Count())
	}
	if s, _ := x.Get(2); s != "x" || base.Lookup("x") != -1 || y.Lookup("x") != -1 || x.Lookup("z") != -1 || z.Lookup("x") != 2 || z.Lookup("b") != 1 {
		t.Error("clones see each other's strings")
	}
}

// PVFFORGE_TEST_NKPI names a real NKPI Script.pvf.
func TestRealNkpi(t *testing.T) {
	p := os.Getenv("PVFFORGE_TEST_NKPI")
	if p == "" {
		t.Skip("PVFFORGE_TEST_NKPI is not set")
	}
	a, err := Open(p, OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	st, scripts := a.StringTable(), 0
	for _, e := range a.Entries() {
		raw, err := a.ReadEntry(e)
		if err != nil || len(raw) != e.DataLen {
			t.Fatalf("%s: %d bytes, want %d, %v", e.Path, len(raw), e.DataLen, err)
		}
		if !IsBinaryScript(raw) {
			continue
		}
		scripts++
		tokens, err := DecodeTokens(raw)
		if err != nil {
			t.Fatal(err)
		}
		for _, tok := range tokens {
			switch tok.Type {
			case TokenSection, TokenCommand, TokenString, TokenCommandSeparator:
				if tok.Value != NkpiEmptyString && int(tok.Value) >= st.Count() {
					t.Fatalf("%s: token %d has no string", e.Path, tok.Type)
				}
			case TokenInt, TokenIntEx, TokenFloat:
			default:
				t.Fatalf("%s: unknown token type %d", e.Path, tok.Type)
			}
		}
	}
	t.Logf("%d files, %d scripts, %d strings", a.FileCount(), scripts, st.Count())
}

func TestOldNkpiRoundTrip(t *testing.T) {
	files := append(slices.Clone(nkpiSample), nkpiTestFile{
		path: "equipment/weapon/empty_marker.equ",
		kind: nkpiScript,
		tokens: []any{
			"\x03[name]",
			nkpiRawToken{kind: 6, value: NkpiEmptyString},
			"\x03[grade]",
			76,
		},
	})
	srcPath := writeNkpiWithKeys(t, nkpiOldKeys, files)
	a, err := Open(srcPath, OpenOptions{})
	if err != nil {
		t.Fatalf("open old NKPI: %v", err)
	}
	defer a.Close()

	if a.FileCount() != len(files) {
		t.Fatalf("file count = %d, want %d", a.FileCount(), len(files))
	}
	raw, err := a.ReadFile("equipment/weapon/a.equ")
	if err != nil {
		t.Fatalf("read old NKPI entry: %v", err)
	}
	text, err := Decompile(raw, a.StringTable(), a.StringView())
	if err != nil || !strings.Contains(text, "时空主宰者项链") {
		t.Fatalf("decompile old NKPI entry: err=%v text=%s", err, text)
	}
	emptyRaw, err := a.ReadFile("equipment/weapon/empty_marker.equ")
	if err != nil {
		t.Fatalf("read empty_marker.equ: %v", err)
	}
	emptyToks, err := DecodeTokens(emptyRaw)
	if err != nil || len(emptyToks) != 4 || emptyToks[1].Value != NkpiEmptyString {
		t.Fatalf("expected preserved empty marker, got toks=%+v err=%v", emptyToks, err)
	}

	st := a.StringTable().Clone()
	edited, errs := Compile("#PVF_File\n[name]\n`旧密钥修改测试`\n[grade]\n99\n", st, false)
	if len(errs) > 0 {
		t.Fatalf("compile edited: %v", errs)
	}
	added, errs := Compile("#PVF_File\n[name]\n`新增旧密钥脚本`\n", st, false)
	if len(errs) > 0 {
		t.Fatalf("compile added: %v", errs)
	}
	// Modify an unrelated number while keeping the 0xFFFFFFFF empty marker token intact.
	emptyToks[3].Value = 77
	editedEmpty := EncodeTokens(emptyToks)
	opts := RepackOptions{
		StringTable: st,
		Overrides: []FileOverride{
			{Path: "equipment/weapon/b.equ", Data: edited},
			{Path: "equipment/weapon/c.equ", Data: added},
			{Path: "equipment/weapon/empty_marker.equ", Data: editedEmpty},
		},
	}
	dstPath := filepath.Join(t.TempDir(), "Script_out.pvf")
	if err := a.Repack(dstPath, opts); err != nil {
		t.Fatalf("repack old NKPI: %v", err)
	}

	b, err := Open(dstPath, OpenOptions{})
	if err != nil {
		t.Fatalf("reopen repacked old NKPI: %v", err)
	}
	defer b.Close()

	if err := b.CheckRepacked(a, opts); err != nil {
		t.Fatalf("check repacked old NKPI: %v", err)
	}
}

func TestNkpiRejectsUnresolvableStringRef(t *testing.T) {
	for _, tc := range []struct {
		name string
		keys nkpiKeyset
	}{
		{"new_keys", nkpiNewKeys},
		{"old_keys", nkpiOldKeys},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := []nkpiTestFile{
				{
					path: "equipment/weapon/bad_ref.equ",
					kind: nkpiScript,
					tokens: []any{
						"\x03[name]",
						nkpiRawToken{kind: 6, value: 0x6}, // points into the middle of "[name]"
						"\x03[grade]",
						76,
					},
				},
			}
			srcPath := writeNkpiWithKeys(t, tc.keys, files)
			a, err := Open(srcPath, OpenOptions{})
			if err != nil {
				t.Fatalf("open: %v", err)
			}
			defer a.Close()

			raw, err := a.ReadFile("equipment/weapon/bad_ref.equ")
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			toks, err := DecodeTokens(raw)
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			toks[3].Value = 77
			out := filepath.Join(t.TempDir(), "out.pvf")
			err = a.Repack(out, RepackOptions{
				StringTable: a.StringTable(),
				Overrides: []FileOverride{
					{Path: "equipment/weapon/bad_ref.equ", Data: EncodeTokens(toks)},
				},
			})
			if err == nil {
				t.Fatal("expected Repack to reject unresolvable string reference 0x6")
			}
		})
	}
}
