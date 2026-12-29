package workspace

import (
	"errors"
	"fmt"
	"math"
	"path"
	"strconv"
	"strings"

	"pvfforge/internal/pvf"
)

type lstDoc struct {
	path   string
	rows   []lstRow
	byCode map[int32][]int

	tail []byte

	text bool
	enc  pvf.Encoding
	eol  string
}

type lstRow struct {
	isEntry bool
	deleted bool
	changed bool
	code    int32
	rel     string

	tokens []pvf.Token
	line   string
}

func (tx *txn) parseLst(lstPath string, raw []byte) (*lstDoc, error) {
	return parseLst(lstPath, raw, tx.enc, tx.str)
}

func parseLst(lstPath string, raw []byte, archiveEnc pvf.Encoding, str strFunc) (*lstDoc, error) {
	d := &lstDoc{path: lstPath, byCode: make(map[int32][]int)}
	if pvf.IsBinaryScript(raw) {
		tokens, tail, err := decodeScript(raw)
		if err != nil {
			return nil, err
		}
		d.tail = tail
		for i := 0; i < len(tokens); i++ {
			if i+1 < len(tokens) && tokens[i].Type == pvf.TokenInt && tokens[i+1].Type == pvf.TokenString {
				rel, _ := str(tokens[i+1].Value)
				d.add(lstRow{isEntry: true, code: tokens[i].Int32(), rel: rel, tokens: tokens[i : i+2 : i+2]})
				i++
				continue
			}
			d.add(lstRow{tokens: tokens[i : i+1 : i+1]})
		}
		return d, nil
	}
	if len(raw) == 0 {
		return d, nil
	}

	enc, clean := pvf.DetectTextEncoding(raw, archiveEnc)
	if !clean || isBinaryAsset(raw) {
		return nil, fmt.Errorf("%q is neither a binary script nor decodable text", lstPath)
	}
	text, _ := pvf.DecodeText(raw, enc)
	d.text, d.enc, d.eol = true, enc, "\n"
	if strings.Contains(text, "\r\n") {
		d.eol = "\r\n"
	}
	for _, line := range strings.Split(text, "\n") {
		row := lstRow{line: line}
		if f := strings.Fields(line); len(f) >= 2 {
			if code, err := strconv.ParseInt(f[0], 10, 32); err == nil {
				row.isEntry, row.code, row.rel = true, int32(code), strings.Trim(f[1], "`")
			}
		}
		d.add(row)
	}
	return d, nil
}

func (d *lstDoc) add(r lstRow) {
	if r.isEntry {
		d.byCode[r.code] = append(d.byCode[r.code], len(d.rows))
	}
	d.rows = append(d.rows, r)
}

func (d *lstDoc) lookup(code int32) (rel string, ok bool) {
	ids := d.byCode[code]
	if len(ids) == 0 {
		return "", false
	}
	return d.rows[ids[len(ids)-1]].rel, true
}

func (d *lstDoc) fullPath(rel string) string { return pvf.ResolveLstFullPath(d.path, rel) }

func (d *lstDoc) entries() []pvf.LstEntry {
	out := make([]pvf.LstEntry, 0, len(d.rows))
	for _, r := range d.rows {
		if r.isEntry && !r.deleted {
			out = append(out, pvf.LstEntry{Code: r.code, RelPath: r.rel, FullPath: d.fullPath(r.rel)})
		}
	}
	return out
}

func (d *lstDoc) codeOf(fullPath string) (int32, bool) {
	for _, r := range d.rows {
		if r.isEntry && !r.deleted && d.fullPath(r.rel) == fullPath {
			return r.code, true
		}
	}
	return 0, false
}

func (d *lstDoc) set(code int32, rel string) {
	ids := d.byCode[code]
	if len(ids) == 0 {
		row := lstRow{isEntry: true, changed: true, code: code, rel: rel}
		if d.text && len(d.rows) > 0 && d.rows[len(d.rows)-1].line == "" && !d.rows[len(d.rows)-1].isEntry {

			last := len(d.rows) - 1
			d.rows = append(d.rows, d.rows[last])
			d.rows[last] = row
			d.byCode[code] = []int{last}
			return
		}
		d.add(row)
		return
	}
	for _, i := range ids {
		if r := &d.rows[i]; r.rel != rel {
			r.rel, r.changed = rel, true
		}
	}
}

func (d *lstDoc) remove(code int32) {
	for _, i := range d.byCode[code] {
		d.rows[i].deleted = true
	}
	delete(d.byCode, code)
}

func (tx *txn) encodeLst(d *lstDoc) ([]byte, error) {
	if d.text {
		var lines []string
		for _, r := range d.rows {
			switch {
			case r.deleted:
			case r.changed:
				line := fmt.Sprintf("%d\t`%s`", r.code, r.rel)
				if d.eol == "\r\n" {
					line += "\r"
				}
				lines = append(lines, line)
			default:
				lines = append(lines, r.line)
			}
		}
		text := strings.Join(lines, "\n")
		if err := checkEncodable(text, d.enc); err != nil {
			return nil, fmt.Errorf("encode %q: %w", d.path, err)
		}
		return pvf.EncodeTextStrict(text, d.enc)
	}
	tokens := make([]pvf.Token, 0, len(d.rows)*2)
	for _, r := range d.rows {
		switch {
		case r.deleted:
		case r.changed:
			id, err := tx.intern(r.rel)
			if err != nil {
				return nil, fmt.Errorf("register path in %q: %w", d.path, err)
			}
			tokens = append(tokens, pvf.Token{Type: pvf.TokenInt, Value: uint32(r.code)}, pvf.Token{Type: pvf.TokenString, Value: id})
		default:
			tokens = append(tokens, r.tokens...)
		}
	}
	return encodeScript(tokens, d.tail), nil
}

func (tx *txn) openLst(lstPath string) (*lstDoc, error) {
	raw, err := tx.mustRead(lstPath)
	if err != nil {
		return nil, err
	}
	return tx.parseLst(lstPath, raw)
}

func (tx *txn) saveLst(d *lstDoc) error {
	data, err := tx.encodeLst(d)
	if err != nil {
		return err
	}
	tx.put(d.path, data)
	return nil
}

func (tx *txn) applyLstOps(d *lstDoc, ops []pvf.LstPatchOp) error {
	if len(ops) == 0 {
		return errors.New("at least one lst operation is required")
	}
	for _, op := range ops {
		action := strings.ToLower(strings.TrimSpace(op.Action))
		switch action {
		case "add":
			if strings.TrimSpace(op.RelPath) == "" {
				return fmt.Errorf("lst add for code %d requires rel_path", op.Code)
			}
			if cur, exists := d.lookup(op.Code); exists {
				return fmt.Errorf("code %d is already registered in %q -> %q; use action=\"set\" with old_path to repoint, or pick a free code", op.Code, d.path, cur)
			}
			full, err := tx.w.checkPath(d.fullPath(op.RelPath))
			if err != nil {
				return fmt.Errorf("lst add for code %d: %w", op.Code, err)
			}
			rel, err := lstRelPath(d.path, full)
			if err != nil {
				return err
			}
			d.set(op.Code, rel)
		case "set", "update":
			if strings.TrimSpace(op.RelPath) == "" {
				return fmt.Errorf("lst set for code %d requires rel_path", op.Code)
			}
			full, err := tx.w.checkPath(d.fullPath(op.RelPath))
			if err != nil {
				return fmt.Errorf("lst set for code %d: %w", op.Code, err)
			}
			rel, err := lstRelPath(d.path, full)
			if err != nil {
				return err
			}
			cur, exists := d.lookup(op.Code)
			if exists && d.fullPath(cur) != full {
				oldSpec := strings.TrimSpace(op.OldPath)
				if oldSpec != "" {
					if d.fullPath(oldSpec) != d.fullPath(cur) {
						return fmt.Errorf("lst set for code %d: old_path %q does not match current registration %q", op.Code, op.OldPath, cur)
					}
				} else if tx.guardStrict {
					return fmt.Errorf("code %d in %q already points to %q; pass old_path=%q to confirm repointing it to %q", op.Code, d.path, cur, cur, rel)
				}
			}

			if !exists || d.fullPath(cur) != full {
				d.set(op.Code, rel)
			}
		case "delete", "remove":
			if _, ok := d.lookup(op.Code); !ok {
				return fmt.Errorf("code %d is not registered in %q", op.Code, d.path)
			}
			d.remove(op.Code)
		default:
			return fmt.Errorf("unsupported lst action %q (expected add, set or delete)", op.Action)
		}
	}
	return nil
}

func lstRelPath(lstPath, fullPath string) (string, error) {
	dir := path.Dir(lstPath)
	if dir == "." {
		return fullPath, nil
	}
	rel, ok := strings.CutPrefix(fullPath, dir+"/")
	if !ok {
		return "", fmt.Errorf("%q cannot be registered in %q: it must be inside %q", fullPath, lstPath, dir+"/")
	}
	return rel, nil
}

func freeCode(used map[int32]bool, start int32) (int32, error) {
	if start <= 0 {
		highest := int32(0)
		for c := range used {
			highest = max(highest, c)
		}
		if highest == math.MaxInt32 {
			start = 1
		} else {
			return highest + 1, nil
		}
	}
	for c := int64(start); c <= math.MaxInt32; c++ {
		if !used[int32(c)] {
			return int32(c), nil
		}
	}
	return 0, errors.New("no free code available")
}

var wellKnownLst = map[string]string{
	"quest":           "n_quest/quest.lst",
	"mission":         "pvp_mission/mission.lst",
	"independentdrop": "etc/independentdrop.lst",
}

func (tx *txn) resolveRegistry(registry, lstPath string) (string, error) {
	if lstPath != "" {
		p := pvf.NormalizePath(lstPath)
		if !strings.HasSuffix(p, ".lst") || !tx.has(p) {
			return "", fmt.Errorf("registry file %q does not exist", p)
		}
		return p, nil
	}
	key := strings.ToLower(strings.TrimSpace(registry))
	if key == "" {
		return "", errors.New("registry or lst_path is required")
	}
	if p, ok := wellKnownLst[key]; ok && tx.has(p) {
		return p, nil
	}
	if p := key + "/" + key + ".lst"; tx.has(p) {
		return p, nil
	}
	idx, err := tx.w.registryIndex()
	if err != nil {
		return "", err
	}
	if reg, ok := idx.Registry(key); ok {
		return reg.LstPath, nil
	}
	return "", fmt.Errorf("unknown registry %q", registry)
}

func (tx *txn) findRegistration(fullPath string) (lstPath string, code int32, ok bool, err error) {
	top, _, _ := strings.Cut(fullPath, "/")
	if p := top + "/" + top + ".lst"; tx.has(p) {
		if d, derr := tx.openLst(p); derr == nil {
			if code, ok := d.codeOf(fullPath); ok {
				return p, code, true, nil
			}
		}
	}
	idx, err := tx.w.registryIndex()
	if err != nil {
		return "", 0, false, err
	}
	for _, reg := range idx.Registries() {
		for _, e := range reg.Entries {
			if e.FullPath == fullPath {
				return reg.LstPath, e.Code, true, nil
			}
		}
	}
	return "", 0, false, nil
}

const (
	equipmentLst = "equipment/equipment.lst"
	stackableLst = "stackable/stackable.lst"
)

func sharedIDRegistry(lstPath string) string {
	switch lstPath {
	case equipmentLst:
		return stackableLst
	case stackableLst:
		return equipmentLst
	}
	return ""
}

func (tx *txn) usedCodes(d *lstDoc) (own, shared map[int32]bool, sharedPath string) {
	own, shared = make(map[int32]bool, len(d.byCode)), map[int32]bool{}
	for c := range d.byCode {
		own[c] = true
	}
	sharedPath = sharedIDRegistry(d.path)
	if sharedPath != "" && tx.has(sharedPath) {
		if other, err := tx.openLst(sharedPath); err == nil {
			for c := range other.byCode {
				shared[c] = true
			}
		}
	}
	return own, shared, sharedPath
}
