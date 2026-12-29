package pvf

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	"golang.org/x/text/transform"
)

type Encoding string

const (
	EncodingAuto Encoding = "auto"
	EncodingTW   Encoding = "tw"
	EncodingCN   Encoding = "cn"
	EncodingKR   Encoding = "kr"
	EncodingJP   Encoding = "jp"
	EncodingUTF8 Encoding = "utf8"
)

func ParseEncoding(s string) (Encoding, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "auto":
		return EncodingAuto, nil
	case "tw", "big5", "cp950", "950":
		return EncodingTW, nil
	case "cn", "gbk", "gb18030", "cp936", "936":
		return EncodingCN, nil
	case "kr", "cp949", "euc-kr", "euckr", "949":
		return EncodingKR, nil
	case "jp", "sjis", "shift-jis", "cp932", "932":
		return EncodingJP, nil
	case "utf8", "utf-8", "65001":
		return EncodingUTF8, nil
	default:
		return "", fmt.Errorf("unsupported PVF encoding %q (expected auto|tw|cn|kr|jp|utf8)", s)
	}
}

func textCodec(enc Encoding) encoding.Encoding {
	switch enc {
	case EncodingTW:
		return traditionalchinese.Big5
	case EncodingCN:
		return simplifiedchinese.GBK
	case EncodingKR:
		return korean.EUCKR
	case EncodingJP:
		return japanese.ShiftJIS
	default:
		return nil
	}
}

func NormalizePath(p string) string {
	p = strings.TrimSpace(p)
	p = strings.ReplaceAll(p, "\\", "/")
	for strings.HasPrefix(p, "/") {
		p = p[1:]
	}
	return strings.ToLower(p)
}

func DecodeFileName(raw []byte) string {
	raw = bytes.TrimRight(raw, "\x00")
	s, err := DecodeText(raw, EncodingKR)
	if err != nil {
		return NormalizePath(string(raw))
	}
	return NormalizePath(s)
}

func EncodeFileName(path string) ([]byte, error) {
	norm := NormalizePath(path)
	return EncodeTextStrict(norm, EncodingKR)
}

func DecodeText(raw []byte, enc Encoding) (string, error) {
	raw = bytes.TrimRight(raw, "\x00")
	if len(raw) == 0 {
		return "", nil
	}
	if enc == EncodingUTF8 {
		return string(raw), nil
	}
	codec := textCodec(enc)
	if codec == nil {
		return string(raw), nil
	}
	out, _, err := transform.Bytes(codec.NewDecoder(), raw)
	if err != nil {
		return string(out), nil
	}
	return string(out), nil
}

func EncodeTextStrict(text string, enc Encoding) ([]byte, error) {
	if len(text) == 0 {
		return nil, nil
	}
	if enc == EncodingUTF8 {
		if !utf8.ValidString(text) {
			return nil, fmt.Errorf("invalid UTF-8 text")
		}
		return []byte(text), nil
	}
	codec := textCodec(enc)
	if codec == nil {
		return []byte(text), nil
	}
	out, _, err := transform.Bytes(codec.NewEncoder(), []byte(text))
	if err != nil {
		return nil, fmt.Errorf("text contains characters not representable in encoding %s: %w", enc, err)
	}
	return out, nil
}

func DetectEncoding(samples [][]byte) Encoding {
	nonASCII := make([][]byte, 0, 1200)
	step := 1
	if len(samples) > 4000 {
		step = len(samples) / 4000
	}
	for i := 0; i < len(samples); i += step {
		if hasHighBytes(samples[i]) {
			nonASCII = append(nonASCII, samples[i])
			if len(nonASCII) >= 1200 {
				break
			}
		}
	}
	if len(nonASCII) == 0 {
		return EncodingTW
	}

	validUTF8 := 0
	for _, b := range nonASCII {
		if utf8.Valid(b) {
			validUTF8++
		}
	}
	if validUTF8*100 >= len(nonASCII)*98 {
		return EncodingUTF8
	}

	candidates := []Encoding{EncodingTW, EncodingCN, EncodingKR}
	bestEnc := EncodingTW
	bestScore := -1 << 30
	for _, enc := range candidates {
		score := scoreEncoding(nonASCII, enc)
		if score > bestScore {
			bestScore = score
			bestEnc = enc
		}
	}
	return bestEnc
}

// DetectTextEncoding detects the encoding of one text file, which may differ from that of the archive.
// Plain ASCII counts as the archive encoding. clean is false if no encoding fits the whole file.
func DetectTextEncoding(raw []byte, archive Encoding) (enc Encoding, clean bool) {
	ascii := true
	for _, b := range raw {
		if b >= utf8.RuneSelf {
			ascii = false
			break
		}
	}
	if ascii {
		return archive, true
	}
	if utf8.Valid(raw) {
		return EncodingUTF8, true
	}
	// Order matters: common Hangul occupies a subset of the range of common GBK characters.
	if commonShare(raw, 0xC8) >= 0.9 && decodesCleanly(raw, EncodingKR) {
		return EncodingKR, true
	}
	if commonShare(raw, 0xD7) >= 0.9 && decodesCleanly(raw, EncodingCN) {
		return EncodingCN, true
	}
	if decodesCleanly(raw, archive) {
		return archive, true
	}
	if guess := DetectEncoding([][]byte{raw}); decodesCleanly(raw, guess) {
		return guess, true
	}
	return archive, false
}

func commonShare(raw []byte, maxLead byte) float64 {
	const minChars = 8
	total, common := 0, 0
	for i := 0; i+1 < len(raw); i++ {
		if raw[i] < 0x80 {
			continue
		}
		lead, trail := raw[i], raw[i+1]
		i++
		if lead >= 0xA1 && lead <= 0xA3 {
			continue
		}
		total++
		if lead >= 0xB0 && lead <= maxLead && trail >= 0xA1 {
			common++
		}
	}
	if total < minChars {
		return 0
	}
	return float64(common) / float64(total)
}

func decodesCleanly(raw []byte, enc Encoding) bool {
	s, err := DecodeText(raw, enc)
	return err == nil && utf8.ValidString(s) && !strings.ContainsRune(s, utf8.RuneError)
}

func hasHighBytes(b []byte) bool {
	for _, c := range b {
		if c >= 0x80 {
			return true
		}
	}
	return false
}

func scoreEncoding(samples [][]byte, enc Encoding) int {
	codec := textCodec(enc)
	if codec == nil {
		return 0
	}
	score := 0
	for _, b := range samples {
		dec := codec.NewDecoder()
		out, _, err := transform.Bytes(dec, b)
		if err != nil {
			score -= 30
			continue
		}
		s := string(out)
		for _, r := range s {
			switch {
			case r == utf8.RuneError:
				score -= 25
			case r >= 0x4E00 && r <= 0x9FFF:
				if enc == EncodingTW || enc == EncodingCN {
					score += 5
				} else {
					score += 1
				}
			case r >= 0xAC00 && r <= 0xD7AF:
				if enc == EncodingKR {
					score += 4
				} else {
					score -= 10
				}
			case (r >= 0x0370 && r <= 0x04FF) || (r >= 0x3040 && r <= 0x30FF) || (r >= 0x3100 && r <= 0x319F):
				// Greek, Cyrillic, Hiragana, Katakana, Bopomofo: classic Big5->GBK collision artifacts (0xA4..0xA8)
				if enc == EncodingJP && r >= 0x3040 && r <= 0x30FF {
					score += 4
				} else {
					score -= 18
				}
			case (r >= 0x2500 && r <= 0x259F) || (r >= 0x2460 && r <= 0x24FF):

				score -= 18
			case r >= 0x3000 && r <= 0x303F || r >= 0xFF00 && r <= 0xFFEF:
				score += 1
			case r < 0x20 && r != '\r' && r != '\n' && r != '\t':
				score -= 20
			}
		}
		score += scoreNativeByteRanges(b, enc)
	}
	return score
}

func scoreNativeByteRanges(b []byte, enc Encoding) int {
	bonus := 0
	for i := 0; i < len(b); i++ {
		c1 := b[i]
		if c1 < 0x80 {
			continue
		}
		if i+1 >= len(b) {
			bonus -= 10
			break
		}
		c2 := b[i+1]
		switch enc {
		case EncodingTW:

			if c1 >= 0xA4 && c1 <= 0xC6 && ((c2 >= 0x40 && c2 <= 0x7E) || (c2 >= 0xA1 && c2 <= 0xFE)) {
				bonus += 4
			} else if c1 >= 0xA1 && c1 <= 0xF9 && ((c2 >= 0x40 && c2 <= 0x7E) || (c2 >= 0xA1 && c2 <= 0xFE)) {
				bonus += 1
			} else {
				bonus -= 8
			}
		case EncodingCN:

			if c1 >= 0xB0 && c1 <= 0xD7 && c2 >= 0xA1 && c2 <= 0xFE {
				bonus += 4
			} else if c1 >= 0x81 && c1 <= 0xFE && c2 >= 0x40 && c2 <= 0xFE && c2 != 0x7F {
				bonus += 1
			} else {
				bonus -= 8
			}
		case EncodingKR:

			if c1 >= 0xB0 && c1 <= 0xC8 && c2 >= 0xA1 && c2 <= 0xFE {
				bonus += 3
			} else if c1 >= 0x81 && c1 <= 0xC6 && ((c2 >= 0x41 && c2 <= 0x5A) || (c2 >= 0x61 && c2 <= 0x7A) || (c2 >= 0x81 && c2 <= 0xFE)) {
				bonus -= 3
			} else if c1 >= 0xCA && c1 <= 0xFD && c2 >= 0xA1 && c2 <= 0xFE {
				bonus += 1
			} else {
				bonus -= 8
			}
		}
		i++
	}
	return bonus
}
