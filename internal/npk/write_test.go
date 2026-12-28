package npk

import (
	"bytes"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func testIMG(pix byte) []byte {
	return buildIMG(2, nil, nil, testFrame{format: FormatARGB8888, compress: 5, w: 1, h: 1, data: []byte{pix, pix, pix, 255}})
}

func mustEntries(t *testing.T, path string) []NPKEntry {
	t.Helper()
	if err := VerifyNPKHeader(path); err != nil {
		t.Fatalf("checksum of %s: %v", path, err)
	}
	entries, err := ReadNPKIndex(path)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func noTempFiles(t *testing.T, dir string) {
	t.Helper()
	left, _ := filepath.Glob(filepath.Join(dir, ".pvfforge-npk-*"))
	if len(left) > 0 {
		t.Errorf("temporary files left behind: %v", left)
	}
}

func TestWriteNPKRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "新 目录")
	out := filepath.Join(dir, "sprite_item.NPK")
	longest := "sprite/" + strings.Repeat("a", 244) + ".img"
	in := []RawEntry{
		{"sprite/item/a.img", testIMG(1)},
		{"sprite/item/empty.img", nil},
		{"sprite/item/b.img", testIMG(2)},
		{"sprite/item/a_copy.img", testIMG(1)},
		{"sprite/补丁/说明.img", testIMG(3)},
		{longest, testIMG(4)},
	}
	for range 2 {
		if err := WriteNPK(out, in); err != nil {
			t.Fatal(err)
		}
	}
	noTempFiles(t, dir)
	entries := mustEntries(t, out)
	if len(entries) != len(in) {
		t.Fatalf("%d entries, want %d", len(entries), len(in))
	}
	st, _ := os.Stat(out)
	for i, e := range entries {
		if e.Name != in[i].Path || e.Size != int64(len(in[i].Data)) {
			t.Errorf("entry %d = %+v, want %q with %d bytes", i, e, in[i].Path, len(in[i].Data))
		}
		if e.Size == 0 {
			if e.Offset != st.Size() {
				t.Errorf("empty entry at %d, want end of file %d", e.Offset, st.Size())
			}
			continue
		}
		if data, err := ReadNPKEntryData(e); err != nil || !bytes.Equal(data, in[i].Data) {
			t.Errorf("data of %q differs: %v", e.Name, err)
		}
	}
	if entries[0].Offset != entries[3].Offset {
		t.Error("identical data was stored twice")
	}

	ps, err := OpenPackSet(dir)
	if err != nil || len(ps.Warnings()) > 0 {
		t.Fatal(err, ps.Warnings())
	}
	if _, n := ps.Count(); n != 5 {
		t.Errorf("PackSet sees %d images, want 5", n)
	}
	if _, _, err := ps.GetFrame("item/a_copy.img", 0, 0); err != nil {
		t.Error(err)
	}

	mem, err := WriteNPKBytes(in)
	if disk, _ := os.ReadFile(out); err != nil || !bytes.Equal(mem, disk) {
		t.Errorf("WriteNPKBytes differs from WriteNPK: %v", err)
	}

	plain, _ := WriteNPKBytes([]RawEntry{{"sprite/x.img", testIMG(1)}, {"sprite/y.img", testIMG(2)}})
	if !bytes.Equal(plain, buildNPK(testFile{"sprite/x.img", testIMG(1)}, testFile{"sprite/y.img", testIMG(2)})) {
		t.Error("layout differs from the reference builder")
	}
}

func TestWriteNPKRejectsBadNames(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"", "a\x00b.img", strings.Repeat("x", 256), "sprite/\U0001F600.img"} {
		if err := WriteNPK(filepath.Join(dir, "x.npk"), []RawEntry{{name, []byte{1}}}); err == nil {
			t.Errorf("name %q was accepted", name)
		}
	}
	if left, _ := os.ReadDir(dir); len(left) > 0 {
		t.Errorf("files left behind: %v", left)
	}
}

func TestRepackNPK(t *testing.T) {
	dir := t.TempDir()
	img := testIMG(7)
	src := filepath.Join(dir, "src.npk")

	raw, _ := WriteNPKBytes([]RawEntry{{"sprite/a.img", img}, {"sprite/b.img", testIMG(8)}, {"sprite/c.img", img}, {"sprite/z.img", testIMG(9)}})
	nameOff := npkHeaderSize + 2*npkEntrySize + 8
	raw[nameOff+7] = npkNameKey[7] ^ 0xff
	copy(raw[npkHeaderSize+3*npkEntrySize+4:], le32(1<<20))
	if err := os.WriteFile(src, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dir, "out", "dst.npk")
	n, err := RepackNPK(src, dst, func(p string) bool { return p != "sprite/b.img" })
	if err != nil || n != 3 {
		t.Fatal(n, err)
	}
	got := mustEntries(t, dst)
	if got[0].Offset != got[1].Offset || got[2].Size != int64(len(testIMG(9))) {
		t.Errorf("sharing or clamping lost: %+v", got)
	}
	out, _ := os.ReadFile(dst)
	if !bytes.Equal(out[npkHeaderSize+npkEntrySize+8:][:npkNameSize], raw[nameOff:][:npkNameSize]) {
		t.Error("raw entry name was not preserved")
	}
	srcEntries, _ := ReadNPKIndex(src)
	if want := PackedSize(slices.Delete(srcEntries, 1, 2), func(string) int64 { return int64(len(raw)) }); want != int64(len(out)) {
		t.Errorf("PackedSize = %d, actual %d", want, len(out))
	}
	if now, _ := os.ReadFile(src); !bytes.Equal(now, raw) {
		t.Error("source was modified")
	}

	none := filepath.Join(dir, "none.npk")
	if n, err := RepackNPK(src, none, func(string) bool { return false }); n != 0 || err != nil {
		t.Error(n, err)
	}
	if _, err := os.Stat(none); !os.IsNotExist(err) {
		t.Error("an empty archive was written")
	}
	if _, err := RepackNPK(src, src, func(string) bool { return true }); err == nil {
		t.Error("repacking onto the source was allowed")
	}
	if err := os.Symlink(src, filepath.Join(dir, "link.npk")); err == nil {
		if _, err := RepackNPK(src, filepath.Join(dir, "link.npk"), func(string) bool { return true }); err == nil {
			t.Error("repacking onto a link to the source was allowed")
		}
	}
}

func TestExtractNPKAndArchives(t *testing.T) {
	dir := t.TempDir()
	first := writeNPK(t, dir, "!patch.npk", testFile{"sprite/a.img", testIMG(1)}, testFile{"banner", []byte("hello, this is not an image at all!")})
	second := writeNPK(t, dir, "sprite.npk", testFile{"sprite/A.img", testIMG(2)}, testFile{"sprite/b.img", testIMG(3)})
	os.WriteFile(filepath.Join(dir, "broken.npk"), []byte("garbage"), 0o644)
	ps, err := OpenPackSet(dir)
	if err != nil {
		t.Fatal(err)
	}
	archives, err := ps.Archives()
	if err != nil || len(archives) != 3 {
		t.Fatal(archives, err)
	}
	if a := archives[0]; a.Path != first || !a.Entries[0].Effective || a.Entries[1].IsIMG {
		t.Errorf("first archive = %+v", a)
	}
	if archives[1].Err == nil {
		t.Error("the broken archive has no error")
	}
	if a := archives[2]; a.Path != second || !a.Entries[0].IsIMG || a.Entries[0].Effective || !a.Entries[1].Effective {
		t.Errorf("last archive = %+v", a)
	}

	a, _ := ps.Entry("a.img")
	b, _ := ps.Entry("b.img")
	out := filepath.Join(t.TempDir(), "patch.npk")
	if err := ExtractNPK(out, []NPKEntry{a, b}); err != nil {
		t.Fatal(err)
	}
	for i, e := range mustEntries(t, out) {
		if data, _ := ReadNPKEntryData(e); !bytes.Equal(data, testIMG([]byte{1, 3}[i])) {
			t.Errorf("%s has the wrong data", e.Name)
		}
	}
	if err := ExtractNPK(first, []NPKEntry{a}); err == nil {
		t.Error("extracting over a source archive was allowed")
	}
}

func TestRealRepack(t *testing.T) {
	dir := os.Getenv("PVFFORGE_TEST_CLIENT_DIR")
	if dir == "" {
		t.Skip("PVFFORGE_TEST_CLIENT_DIR is not set")
	}
	if sub := filepath.Join(dir, "ImagePacks2"); dirExists(sub) {
		dir = sub
	}
	if testing.Short() || !dirExists(dir) {
		t.Skip("no real client")
	}
	files, err := listNPKFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	rng := rand.New(rand.NewPCG(1, 2))
	repacked := 0
	for i := 0; i < len(files); i += 90 {
		src, dst := files[i], filepath.Join(out, "repack.NPK")
		before, err := ReadNPKIndex(src)
		if err != nil {
			t.Fatal(err)
		}
		st, _ := os.Stat(src)
		drop := map[string]bool{}
		for _, e := range before {
			drop[e.Name] = rng.IntN(3) == 0
		}
		kept := slices.DeleteFunc(before, func(e NPKEntry) bool { return drop[e.Name] })
		n, err := RepackNPK(src, dst, func(p string) bool { return !drop[p] })
		if err != nil || n != len(kept) {
			t.Fatalf("%s: kept %d of %d: %v", src, n, len(kept), err)
		}
		if n == 0 {
			continue
		}
		after := mustEntries(t, dst)
		for j, e := range after {
			if kept[j].Offset >= st.Size() || kept[j].Size == 0 {
				continue
			}
			want, err1 := ReadNPKEntryData(kept[j])
			got, err2 := ReadNPKEntryData(e)
			if err1 != nil || err2 != nil || e.Name != kept[j].Name || !bytes.Equal(got, want) {
				t.Fatalf("%s: entry %s differs (%v, %v)", src, kept[j].Name, err1, err2)
			}
		}
		if fi, _ := os.Stat(dst); fi.Size() != PackedSize(kept, func(string) int64 { return st.Size() }) {
			t.Errorf("%s: PackedSize is wrong", src)
		}
		repacked++
	}
	t.Logf("repacked and verified %d of %d real archives", repacked, len(files))
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}
