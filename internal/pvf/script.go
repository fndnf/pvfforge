package pvf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type ScriptType byte

const (
	TokenInt              ScriptType = 2
	TokenIntEx            ScriptType = 3
	TokenFloat            ScriptType = 4
	TokenSection          ScriptType = 5
	TokenCommand          ScriptType = 6
	TokenString           ScriptType = 7
	TokenCommandSeparator ScriptType = 8
	TokenStringLinkIndex  ScriptType = 9
	TokenStringLink       ScriptType = 10
)

type Token struct {
	Type  ScriptType
	Value uint32
}

func (t Token) Int32() int32 { return int32(t.Value) }

func (t Token) Float32() float32 { return math.Float32frombits(t.Value) }

func IsBinaryScript(data []byte) bool {
	return len(data) >= 2 && data[0] == 0xB0 && data[1] == 0xD0
}

func DecodeTokens(data []byte) ([]Token, error) {
	if !IsBinaryScript(data) {
		return nil, fmt.Errorf("not a binary PVF script (missing 0xB0 0xD0 header)")
	}
	if len(data) < 7 {
		return nil, nil
	}
	count := (len(data) - 2) / 5
	tokens := make([]Token, 0, count)
	for i := 2; i+5 <= len(data); i += 5 {
		tokens = append(tokens, Token{
			Type:  ScriptType(data[i]),
			Value: binary.LittleEndian.Uint32(data[i+1 : i+5]),
		})
	}
	return tokens, nil
}

func EncodeTokens(tokens []Token) []byte {
	out := make([]byte, 2+len(tokens)*5)
	out[0] = 0xB0
	out[1] = 0xD0
	pos := 2
	for _, tok := range tokens {
		out[pos] = byte(tok.Type)
		binary.LittleEndian.PutUint32(out[pos+1:pos+5], tok.Value)
		pos += 5
	}
	return out
}

func FormatFloat(f float32) string {
	s := strconv.FormatFloat(float64(f), 'g', -1, 32)
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return s
}

func Decompile(data []byte, st *StringTable, sv *StringView) (string, error) {
	tokens, err := DecodeTokens(data)
	if err != nil {
		return "", err
	}
	return DecompileTokens(tokens, st, sv), nil
}

func DecompileTokens(tokens []Token, st *StringTable, sv *StringView) string {
	text, _ := DecompileTokensWithLines(tokens, st, sv)
	return text
}

// DecompileTokensWithLines decompiles tokens and returns the 1-based start line
// of each token in the resulting text.
func DecompileTokensWithLines(tokens []Token, st *StringTable, sv *StringView) (string, []int) {
	var sb strings.Builder
	lines := make([]int, len(tokens))
	sb.WriteString("#PVF_File\r\n")
	line := 2

	for i := 0; i < len(tokens); i++ {
		tok := tokens[i]
		switch tok.Type {
		case TokenSection:
			txt, ok := st.Get(int(tok.Value))
			if !ok {
				txt = fmt.Sprintf("[<missing:%d>]", tok.Value)
			}
			sb.WriteString("\r\n")
			line++
			lines[i] = line
			sb.WriteString(txt)
			sb.WriteString("\r\n")
			line += 1 + strings.Count(txt, "\n")

		case TokenStringLinkIndex:
			lines[i] = line
			if i+1 < len(tokens) && tokens[i+1].Type == TokenStringLink {
				lines[i+1] = line
				strID := int(tok.Int32())
				key, _ := st.Get(int(tokens[i+1].Value))
				resolved, _ := sv.Lookup(strID, key)
				sb.WriteString("<")
				sb.WriteString(strconv.Itoa(strID))
				sb.WriteString("::")
				sb.WriteString(key)
				sb.WriteString("`")
				sb.WriteString(resolved)
				sb.WriteString("`>\r\n")
				line += 1 + strings.Count(key, "\n") + strings.Count(resolved, "\n")
				i++
			} else {
				sb.WriteString(fmt.Sprintf("{9=%d}\t", tok.Int32()))
			}

		case TokenStringLink:
			lines[i] = line
			key, _ := st.Get(int(tok.Value))
			sb.WriteString("<0::")
			sb.WriteString(key)
			sb.WriteString("``>\r\n")
			line += 1 + strings.Count(key, "\n")

		case TokenString:
			lines[i] = line
			txt, _ := st.Get(int(tok.Value))
			sb.WriteString("`")
			sb.WriteString(txt)
			sb.WriteString("`\r\n")
			line += 1 + strings.Count(txt, "\n")

		case TokenCommand, TokenCommandSeparator:
			lines[i] = line
			txt, _ := st.Get(int(tok.Value))
			sb.WriteString("{")
			sb.WriteString(strconv.Itoa(int(tok.Type)))
			sb.WriteString("=`")
			sb.WriteString(txt)
			sb.WriteString("`}\r\n")
			line += 1 + strings.Count(txt, "\n")

		case TokenIntEx:
			lines[i] = line
			sb.WriteString("{3=")
			sb.WriteString(strconv.FormatInt(int64(tok.Int32()), 10))
			sb.WriteString("}\t")

		case TokenFloat:
			lines[i] = line
			sb.WriteString(FormatFloat(tok.Float32()))
			sb.WriteByte('\t')

		case TokenInt:
			lines[i] = line
			sb.WriteString(strconv.FormatInt(int64(tok.Int32()), 10))
			sb.WriteByte('\t')

		default:
			lines[i] = line
			sb.WriteString(fmt.Sprintf("{%d=%d}\t", tok.Type, tok.Int32()))
		}
	}
	sb.WriteString("\r\n")
	return sb.String(), lines
}

type CompileError struct {
	Line    int
	Token   string
	Message string
}

func (e CompileError) Error() string {
	return fmt.Sprintf("line %d (%q): %s", e.Line, e.Token, e.Message)
}

func Compile(scriptText string, st *StringTable, readOnly bool) ([]byte, []CompileError) {
	tokens, errs := CompileToTokens(scriptText, st, readOnly)
	if len(errs) > 0 {
		return nil, errs
	}
	return EncodeTokens(tokens), nil
}

func CompileToTokens(scriptText string, st *StringTable, readOnly bool) ([]Token, []CompileError) {
	norm := strings.ReplaceAll(scriptText, "\r\n", "\n")
	norm = strings.ReplaceAll(norm, "\r", "\n")
	lines := strings.Split(norm, "\n")

	var tokens []Token
	var errs []CompileError

	intern := func(s string, line int, rawTok string) (uint32, bool) {
		if idx := st.Lookup(s); idx >= 0 {
			return uint32(idx), true
		}
		if readOnly {
			errs = append(errs, CompileError{Line: line, Token: rawTok, Message: "string not found in stringtable (read-only compile)"})
			return 0, false
		}
		idx, err := st.Intern(s)
		if err != nil {
			errs = append(errs, CompileError{Line: line, Token: rawTok, Message: err.Error()})
			return 0, false
		}
		return uint32(idx), true
	}

	var inQuoted bool
	var quoteStartLine int
	var quoteBuf strings.Builder

	emitToken := func(tok string, line int) {
		if tok == "" {
			return
		}
		switch tok[0] {
		case '[':
			if len(tok) >= 2 && tok[len(tok)-1] == ']' {
				if id, ok := intern(tok, line, tok); ok {
					tokens = append(tokens, Token{Type: TokenSection, Value: id})
				}
				return
			}
			errs = append(errs, CompileError{Line: line, Token: tok, Message: "unclosed section tag"})

		case '`':
			if len(tok) >= 2 && tok[len(tok)-1] == '`' {
				inner := tok[1 : len(tok)-1]
				if id, ok := intern(inner, line, tok); ok {
					tokens = append(tokens, Token{Type: TokenString, Value: id})
				}
				return
			}
			errs = append(errs, CompileError{Line: line, Token: tok, Message: "unclosed string literal"})

		case '<':
			if len(tok) >= 4 && tok[len(tok)-1] == '>' {
				inner := tok[1 : len(tok)-1]
				sep := strings.Index(inner, "::")
				if sep > 0 {
					strID, err := strconv.ParseInt(inner[:sep], 10, 32)
					if err != nil {
						errs = append(errs, CompileError{Line: line, Token: tok, Message: "invalid stringlink index"})
						return
					}
					rest := inner[sep+2:]
					key := rest
					if bt := strings.IndexByte(rest, '`'); bt >= 0 {
						key = rest[:bt]
					}
					if id, ok := intern(key, line, tok); ok {
						tokens = append(tokens,
							Token{Type: TokenStringLinkIndex, Value: uint32(int32(strID))},
							Token{Type: TokenStringLink, Value: id},
						)
					}
					return
				}
			}
			errs = append(errs, CompileError{Line: line, Token: tok, Message: "malformed stringlink token"})

		case '{':
			if len(tok) >= 4 && tok[len(tok)-1] == '}' {
				inner := tok[1 : len(tok)-1]
				eq := strings.IndexByte(inner, '=')
				if eq > 0 {
					typeNum, err := strconv.ParseUint(inner[:eq], 10, 8)
					if err != nil || typeNum == 0 {
						errs = append(errs, CompileError{Line: line, Token: tok, Message: "invalid brace token type"})
						return
					}
					valPart := inner[eq+1:]
					if len(valPart) >= 2 && valPart[0] == '`' && valPart[len(valPart)-1] == '`' {
						s := valPart[1 : len(valPart)-1]
						if id, ok := intern(s, line, tok); ok {
							tokens = append(tokens, Token{Type: ScriptType(typeNum), Value: id})
						}
						return
					}
					iv, err := strconv.ParseInt(valPart, 10, 32)
					if err != nil {
						errs = append(errs, CompileError{Line: line, Token: tok, Message: "invalid brace integer value"})
						return
					}
					tokens = append(tokens, Token{Type: ScriptType(typeNum), Value: uint32(int32(iv))})
					return
				}
			}
			errs = append(errs, CompileError{Line: line, Token: tok, Message: "malformed brace token"})

		default:
			if strings.ContainsAny(tok, ".eE") {
				fv, err := strconv.ParseFloat(tok, 32)
				if err != nil {
					errs = append(errs, CompileError{Line: line, Token: tok, Message: "invalid float token"})
					return
				}
				tokens = append(tokens, Token{Type: TokenFloat, Value: math.Float32bits(float32(fv))})
				return
			}
			iv, err := strconv.ParseInt(tok, 10, 32)
			if err != nil {
				errs = append(errs, CompileError{Line: line, Token: tok, Message: "unknown token"})
				return
			}
			tokens = append(tokens, Token{Type: TokenInt, Value: uint32(int32(iv))})
		}
	}

	processLineTail := func(lineStr string, lineNo int) {
		i := 0
		n := len(lineStr)
		for i < n {
			c := lineStr[i]
			if c == ' ' || c == '\t' {
				i++
				continue
			}

			if c == '/' && i+1 < n && lineStr[i+1] == '/' {
				return
			}
			start := i
			switch c {
			case '[':
				end := strings.IndexByte(lineStr[i+1:], ']')
				if end >= 0 {
					i = i + 1 + end + 1
				} else {
					i = n
				}
				emitToken(lineStr[start:i], lineNo)
			case '{':

				end := findClosingBrace(lineStr, i)
				if end >= 0 {
					i = end + 1
				} else {
					i = n
				}
				emitToken(lineStr[start:i], lineNo)
			case '<':
				end := findClosingAngle(lineStr, i)
				if end >= 0 {
					i = end + 1
				} else {
					i = n
				}
				emitToken(lineStr[start:i], lineNo)
			case '`':
				end := strings.IndexByte(lineStr[i+1:], '`')
				if end >= 0 {
					i = i + 1 + end + 1
					emitToken(lineStr[start:i], lineNo)
				} else {

					quoteBuf.Reset()
					quoteBuf.WriteString(lineStr[start:])
					quoteBuf.WriteString("\r\n")
					inQuoted = true
					quoteStartLine = lineNo
					return
				}
			default:
				for i < n && lineStr[i] != ' ' && lineStr[i] != '\t' {
					if lineStr[i] == '/' && i+1 < n && lineStr[i+1] == '/' {
						break
					}
					i++
				}
				emitToken(lineStr[start:i], lineNo)
			}
		}
	}

	for idx, line := range lines {
		lineNo := idx + 1
		if !inQuoted {
			trimmed := strings.TrimSpace(line)
			lower := strings.ToLower(trimmed)
			if trimmed == "" || lower == "#pvf_file" || lower == "#pvf_file_add" {
				continue
			}
			processLineTail(line, lineNo)
			continue
		}

		closeIdx := strings.IndexByte(line, '`')
		if closeIdx < 0 {
			quoteBuf.WriteString(line)
			quoteBuf.WriteString("\r\n")
			continue
		}
		quoteBuf.WriteString(line[:closeIdx+1])
		inQuoted = false
		emitToken(quoteBuf.String(), quoteStartLine)
		quoteBuf.Reset()
		if closeIdx+1 < len(line) {
			processLineTail(line[closeIdx+1:], lineNo)
		}
	}

	if inQuoted {
		errs = append(errs, CompileError{Line: quoteStartLine, Token: quoteBuf.String(), Message: "unterminated multiline string"})
	}
	return tokens, errs
}

func findClosingBrace(s string, start int) int {
	inTick := false
	for i := start + 1; i < len(s); i++ {
		if s[i] == '`' {
			inTick = !inTick
		} else if s[i] == '}' && !inTick {
			return i
		}
	}
	return -1
}

func findClosingAngle(s string, start int) int {
	inTick := false
	for i := start + 1; i < len(s); i++ {
		if s[i] == '`' {
			inTick = !inTick
		} else if s[i] == '>' && !inTick {
			return i
		}
	}
	return -1
}

type Section struct {
	Name        string
	StartIndex  int
	EndIndex    int
	HasCloseTag bool
	Values      []Token
}

func ParseSections(tokens []Token, st *StringTable) []Section {
	var sections []Section
	for i := 0; i < len(tokens); {
		if tokens[i].Type != TokenSection {
			i++
			continue
		}
		name, _ := st.Get(int(tokens[i].Value))
		if strings.HasPrefix(name, "[/") {
			i++
			continue
		}
		closeTag := "[/" + strings.TrimPrefix(name, "[")
		sec := Section{
			Name:       name,
			StartIndex: i,
		}
		j := i + 1

		depth := 0
		closePos := -1
		for k := j; k < len(tokens); k++ {
			if tokens[k].Type == TokenSection {
				tname, _ := st.Get(int(tokens[k].Value))
				if tname == name {
					depth++
				} else if tname == closeTag {
					if depth == 0 {
						closePos = k
						break
					}
					depth--
				}
			}
		}

		if closePos >= 0 {
			sec.HasCloseTag = true
			sec.Values = tokens[j:closePos]
			sec.EndIndex = closePos + 1
			i = closePos + 1
		} else {

			for j < len(tokens) && tokens[j].Type != TokenSection {
				j++
			}
			sec.Values = tokens[i+1 : j]
			sec.EndIndex = j
			i = j
		}
		sections = append(sections, sec)
	}
	return sections
}

func FindSection(sections []Section, name string) (*Section, bool) {
	for i := range sections {
		if sections[i].Name == name {
			return &sections[i], true
		}
	}
	return nil, false
}

func FindAllSections(sections []Section, name string) []Section {
	var out []Section
	for _, s := range sections {
		if s.Name == name {
			out = append(out, s)
		}
	}
	return out
}

func SectionString(sec Section, st *StringTable, sv *StringView) string {
	for i := 0; i < len(sec.Values); i++ {
		tok := sec.Values[i]
		switch tok.Type {
		case TokenString:
			s, _ := st.Get(int(tok.Value))
			return s
		case TokenStringLinkIndex:
			if i+1 < len(sec.Values) && sec.Values[i+1].Type == TokenStringLink {
				key, _ := st.Get(int(sec.Values[i+1].Value))
				if resolved, ok := sv.Lookup(int(tok.Int32()), key); ok {
					return resolved
				}
				return key
			}
		}
	}
	return ""
}

func SectionInts(sec Section) []int32 {
	var out []int32
	for _, tok := range sec.Values {
		if tok.Type == TokenInt || tok.Type == TokenIntEx {
			out = append(out, tok.Int32())
		}
	}
	return out
}

func SectionStrings(sec Section, st *StringTable, sv *StringView) []string {
	var out []string
	for i := 0; i < len(sec.Values); i++ {
		tok := sec.Values[i]
		switch tok.Type {
		case TokenString:
			s, _ := st.Get(int(tok.Value))
			out = append(out, s)
		case TokenStringLinkIndex:
			if i+1 < len(sec.Values) && sec.Values[i+1].Type == TokenStringLink {
				key, _ := st.Get(int(sec.Values[i+1].Value))
				if resolved, ok := sv.Lookup(int(tok.Int32()), key); ok {
					out = append(out, resolved)
				} else {
					out = append(out, key)
				}
				i++
			}
		}
	}
	return out
}

func ReplaceSection(tokens []Token, st *StringTable, sectionName string, newValues []Token, closed bool) ([]Token, error) {
	secs := ParseSections(tokens, st)
	if sec, ok := FindSection(secs, sectionName); ok {
		var rebuilt []Token
		rebuilt = append(rebuilt, tokens[:sec.StartIndex+1]...)
		rebuilt = append(rebuilt, newValues...)
		if sec.HasCloseTag {
			rebuilt = append(rebuilt, tokens[sec.EndIndex-1])
		}
		rebuilt = append(rebuilt, tokens[sec.EndIndex:]...)
		return rebuilt, nil
	}

	openID, err := st.Intern(sectionName)
	if err != nil {
		return nil, err
	}
	out := append([]Token(nil), tokens...)
	out = append(out, Token{Type: TokenSection, Value: uint32(openID)})
	out = append(out, newValues...)
	if closed {
		closeName := "[/" + strings.TrimPrefix(sectionName, "[")
		closeID, err := st.Intern(closeName)
		if err != nil {
			return nil, err
		}
		out = append(out, Token{Type: TokenSection, Value: uint32(closeID)})
	}
	return out, nil
}

func DecodeFileText(path string, raw []byte, st *StringTable, sv *StringView, enc Encoding) (string, bool, error) {
	if IsBinaryScript(raw) {
		txt, err := Decompile(raw, st, sv)
		return txt, true, err
	}

	if bytes.Contains(raw[:min(len(raw), 512)], []byte{0}) && !strings.HasSuffix(NormalizePath(path), ".str") {
		txt, err := DecodeText(raw, enc)
		return txt, false, err
	}
	txt, err := DecodeText(raw, enc)
	return txt, false, err
}
