package pvf

import (
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"
)

type LstEntry struct {
	Code     int32  `json:"code"`
	RelPath  string `json:"rel_path"`
	FullPath string `json:"full_path"`
}

func ResolveLstFullPath(lstPath, relPath string) string {
	rel := NormalizePath(relPath)
	lstDir := path.Dir(NormalizePath(lstPath))
	if lstDir == "." || lstDir == "" {
		return rel
	}
	if strings.HasPrefix(rel, lstDir+"/") {
		return rel
	}
	return NormalizePath(lstDir + "/" + rel)
}

func ParseLst(data []byte, lstPath string, st *StringTable, enc Encoding) ([]LstEntry, error) {
	if len(data) == 0 {
		return nil, nil
	}
	if IsBinaryScript(data) {
		tokens, err := DecodeTokens(data)
		if err != nil {
			return nil, err
		}
		entries := make([]LstEntry, 0, len(tokens)/2)
		for i := 0; i+1 < len(tokens); i++ {
			if tokens[i].Type == TokenInt && tokens[i+1].Type == TokenString {
				rel, _ := st.Get(int(tokens[i+1].Value))
				entries = append(entries, LstEntry{
					Code:     tokens[i].Int32(),
					RelPath:  rel,
					FullPath: ResolveLstFullPath(lstPath, rel),
				})
				i++
			}
		}
		return entries, nil
	}

	enc, _ = DetectTextEncoding(data, enc)
	text, err := DecodeText(data, enc)
	if err != nil {
		return nil, err
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	var entries []LstEntry
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		code, err := strconv.ParseInt(fields[0], 10, 32)
		if err != nil {
			continue
		}
		rel := strings.Trim(fields[1], "`")
		entries = append(entries, LstEntry{
			Code:     int32(code),
			RelPath:  rel,
			FullPath: ResolveLstFullPath(lstPath, rel),
		})
	}
	return entries, nil
}

func EncodeLst(entries []LstEntry, st *StringTable) ([]byte, error) {
	tokens := make([]Token, 0, len(entries)*2)
	for _, e := range entries {
		id, err := st.Intern(e.RelPath)
		if err != nil {
			return nil, fmt.Errorf("intern lst path %q: %w", e.RelPath, err)
		}
		tokens = append(tokens,
			Token{Type: TokenInt, Value: uint32(e.Code)},
			Token{Type: TokenString, Value: uint32(id)},
		)
	}
	return EncodeTokens(tokens), nil
}

type LstPatchOp struct {
	Action  string `json:"action"`
	Code    int32  `json:"code"`
	RelPath string `json:"rel_path,omitempty"`
	OldPath string `json:"old_path,omitempty"`
}

func PatchLst(existing []LstEntry, lstPath string, ops []LstPatchOp) ([]LstEntry, error) {
	byCode := make(map[int32]LstEntry, len(existing)+len(ops))
	order := make([]int32, 0, len(existing)+len(ops))
	for _, e := range existing {
		if _, seen := byCode[e.Code]; !seen {
			order = append(order, e.Code)
		}
		byCode[e.Code] = e
	}

	for _, op := range ops {
		switch strings.ToLower(strings.TrimSpace(op.Action)) {
		case "set", "add", "update":
			if strings.TrimSpace(op.RelPath) == "" {
				return nil, fmt.Errorf("lst patch set for code %d requires rel_path", op.Code)
			}
			rel := NormalizePath(op.RelPath)
			if _, existed := byCode[op.Code]; !existed {
				order = append(order, op.Code)
			}
			byCode[op.Code] = LstEntry{
				Code:     op.Code,
				RelPath:  rel,
				FullPath: ResolveLstFullPath(lstPath, rel),
			}
		case "delete", "remove":
			delete(byCode, op.Code)
		default:
			return nil, fmt.Errorf("unsupported lst patch action %q", op.Action)
		}
	}

	out := make([]LstEntry, 0, len(byCode))
	seen := make(map[int32]struct{}, len(byCode))
	for _, code := range order {
		if e, ok := byCode[code]; ok {
			if _, dup := seen[code]; !dup {
				seen[code] = struct{}{}
				out = append(out, e)
			}
		}
	}
	return out, nil
}

func NextAvailableCode(entries []LstEntry, startCode int32) int32 {
	used := make(map[int32]struct{}, len(entries))
	maxCode := startCode - 1
	for _, e := range entries {
		used[e.Code] = struct{}{}
		if e.Code > maxCode {
			maxCode = e.Code
		}
	}
	if startCode > 0 {
		for c := startCode; c < startCode+1000000; c++ {
			if _, exists := used[c]; !exists {
				return c
			}
		}
	}
	return maxCode + 1
}

func SortLstByCode(entries []LstEntry) []LstEntry {
	cp := append([]LstEntry(nil), entries...)
	sort.Slice(cp, func(i, j int) bool { return cp[i].Code < cp[j].Code })
	return cp
}
