package pvf

import (
	"encoding/binary"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

type encodedString struct {
	text string
	enc  Encoding
}

// buildMixed writes an archive whose string table and .str files use different encodings.
// Strings in used are the [name] of one script each; unused ones are only in the table.
func buildMixed(t *testing.T, used, unused []encodedString, strs map[string]encodedString, link string) string {
	t.Helper()
	encode := func(s encodedString) []byte {
		raw, err := EncodeTextStrict(s.text, s.enc)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	st := NewStringTable(EncodingUTF8)
	add := func(raw []byte) uint32 {
		st.entries = append(st.entries, StringEntry{Index: len(st.entries), RawBytes: raw})
		return uint32(len(st.entries) - 1)
	}
	files := map[string][]byte{}
	name := add([]byte("[name]"))
	for _, s := range unused {
		add(encode(s))
	}
	for i, s := range used {
		files[fmt.Sprintf("equipment/%d.equ", i)] = EncodeTokens([]Token{{TokenSection, name}, {TokenString, add(encode(s))}})
	}
	list := []byte{0xB0, 0xD0}
	for i, p := range []string{"str/a.str", "str/b.str", "str/c.str"} {
		s, ok := strs[p]
		if !ok {
			continue
		}
		files[p] = encode(s)
		list = append(list, byte(TokenInt))
		list = binary.LittleEndian.AppendUint32(list, uint32(i))
		list = append(list, byte(TokenString))
		list = binary.LittleEndian.AppendUint32(list, add([]byte(p)))
	}
	files["n_string.lst"] = list
	if link != "" {
		files["equipment/linked.equ"] = EncodeTokens([]Token{{TokenSection, name}, {TokenStringLinkIndex, 0}, {TokenStringLink, add([]byte(link))}})
	}
	files["stringtable.bin"] = st.Encode()
	path := filepath.Join(t.TempDir(), "Script.pvf")
	if err := CreateSyntheticArchive(path, nil, 1, files); err != nil {
		t.Fatal(err)
	}
	return path
}

func openAuto(t *testing.T, path string) *Archive {
	t.Helper()
	a, err := Open(path, OpenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Close() })
	return a
}

func numbered(n int, text string, enc Encoding) []encodedString {
	out := make([]encodedString, n)
	for i := range out {
		out[i] = encodedString{fmt.Sprintf("%s%d", text, i), enc}
	}
	return out
}

// A Simplified Chinese PVF made from a Traditional one keeps thousands of unused Big5 strings.
func TestAutoEncodingIgnoresUnusedStrings(t *testing.T) {
	leftovers := numbered(3000, "敏捷之靈蠶絲腰帶設計圖", EncodingTW)
	str := map[string]encodedString{"str/a.str": {"name_1>鬼斩\r\nname_2>向前方挥动武器，攻击前方的敌人\r\n", EncodingCN}}

	for _, c := range []struct {
		name string
		used []encodedString
	}{
		{"names in scripts", numbered(200, "破旧的骑士长剑", EncodingCN)},
		{"names only in .str files", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			a := openAuto(t, buildMixed(t, c.used, leftovers, str, "name_1"))
			if a.Encoding() != EncodingCN || a.StringTable().Encoding() != EncodingCN {
				t.Fatalf("encoding = %s, table = %s", a.Encoding(), a.StringTable().Encoding())
			}
			raw, err := a.ReadFile("equipment/linked.equ")
			if err != nil {
				t.Fatal(err)
			}
			if text, err := Decompile(raw, a.StringTable(), a.StringView()); err != nil || !strings.Contains(text, "`鬼斩`") {
				t.Errorf("err=%v text=%q", err, text)
			}
		})
	}
}

func TestStrFilesKeepTheirOwnEncoding(t *testing.T) {
	path := buildMixed(t, numbered(200, "藍色迷月公主褲子", EncodingTW), nil, map[string]encodedString{
		"str/a.str": {"k>鬼斬：向前方揮動武器，攻擊前方的敵人\r\n", EncodingTW},
		"str/b.str": {"k>鬼斩：向前方挥动武器，攻击前方的敌人\r\n", EncodingCN},
		"str/c.str": {"k>鬼斩\r\n", EncodingUTF8},
	}, "")
	a := openAuto(t, path)
	if a.Encoding() != EncodingTW {
		t.Fatalf("encoding = %s", a.Encoding())
	}
	for i, want := range []string{"鬼斬：向前方揮動武器，攻擊前方的敵人", "鬼斩：向前方挥动武器，攻击前方的敌人", "鬼斩"} {
		if got, ok := a.StringView().Lookup(i, "k"); !ok || got != want {
			t.Errorf("file %d: %q, want %q", i, got, want)
		}
	}
	raw, err := a.ReadFile("str/b.str")
	if err != nil {
		t.Fatal(err)
	}
	if text, _, err := DecodeFileText("str/b.str", raw, a.StringTable(), a.StringView(), a.Encoding()); err != nil || !strings.Contains(text, "攻击前方的敌人") {
		t.Errorf("err=%v text=%q", err, text)
	}

	forced, err := Open(path, OpenOptions{Encoding: EncodingKR})
	if err != nil {
		t.Fatal(err)
	}
	defer forced.Close()
	if forced.Encoding() != EncodingKR {
		t.Errorf("an explicit encoding must win, got %s", forced.Encoding())
	}
}
