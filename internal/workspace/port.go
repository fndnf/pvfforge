package workspace

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"pvfforge/internal/index"
	"pvfforge/internal/pvf"
)

type PortResult struct {
	TargetPath string `json:"target_path"`
	DryRun     bool   `json:"dry_run"`
	OpID       string `json:"op_id,omitempty"`

	LstPath      string `json:"lst_path,omitempty"`
	RefCode      int32  `json:"ref_code,omitempty"`
	Code         int32  `json:"code,omitempty"`
	CodeRemapped bool   `json:"code_remapped,omitempty"`

	Copied   []string `json:"copied"`
	Existing []string `json:"existing,omitempty"`
	Missing  []string `json:"missing,omitempty"`

	ClientImages []string `json:"client_images,omitempty"`
	ClientSounds []string `json:"client_sounds,omitempty"`

	Warnings []string   `json:"warnings,omitempty"`
	Diffs    []FileDiff `json:"diffs,omitempty"`
}

func (w *Workspace) PortFromRef(targetPath string, newCode *int32, dryRun bool) (*PortResult, error) {
	w.opMu.Lock()
	defer w.opMu.Unlock()
	if w.isNkpi() {
		return nil, fmt.Errorf("%w：不能从参考 PVF 移植", pvf.ErrNkpiLimit)
	}
	refIdx, err := w.refRegistryIndex()
	if err != nil {
		return nil, err
	}
	target, err := w.checkPath(targetPath)
	if err != nil {
		return nil, err
	}
	primaryIdx, err := w.registryIndex()
	if err != nil {
		return nil, err
	}
	plan, err := index.BuildPortPlan(primaryIdx, refIdx, target)
	if err != nil {
		return nil, err
	}

	tx := w.begin()
	res := &PortResult{
		TargetPath: target, DryRun: dryRun,
		ClientImages: plan.Dependencies.ClientImages, ClientSounds: plan.Dependencies.ClientSounds,
	}
	pt := &porter{tx: tx, ref: w.ref, res: res}
	for _, p := range plan.Dependencies.MissingFiles {
		if w.Has(p) {
			res.Existing = append(res.Existing, p)
		} else {
			res.Missing = append(res.Missing, p)
		}
	}
	if len(res.Missing) > 0 {
		res.warn("%d referenced file(s) exist in neither PVF", len(res.Missing))
	}

	for _, p := range append([]string{target}, plan.FilesToCopy...) {
		if p == stringTablePath || slices.Contains(res.Copied, p) {
			continue
		}
		data, err := pt.convert(p)
		if err != nil {
			return nil, fmt.Errorf("port %q: %w", p, err)
		}
		if p == target && w.Has(p) {
			res.warn("%q already exists in the primary PVF and is replaced", p)
		}
		tx.set(p, txnFile{data: data, origin: data})
		res.Copied = append(res.Copied, p)
	}
	for _, p := range plan.ExistingFiles {
		if p == target || p == stringTablePath {
			continue
		}
		res.Existing = append(res.Existing, p)
		if !pt.sameContent(p) {
			res.warn("dependency %q exists in both PVFs with different content; the primary version is kept", p)
		}
	}
	slices.Sort(res.Existing)

	if err := pt.register(primaryIdx, refIdx, newCode); err != nil {
		return nil, err
	}

	if dryRun {
		res.Diffs, err = tx.previewDiffs()
		return res, err
	}
	op, err := tx.commit(opPort, "port "+target, "")
	if err != nil {
		return nil, err
	}
	if op != nil {
		res.OpID = op.ID
	}
	return res, nil
}

func (r *PortResult) warn(format string, args ...any) {
	r.Warnings = append(r.Warnings, fmt.Sprintf(format, args...))
}

type porter struct {
	tx  *txn
	ref *pvf.Archive
	res *PortResult
}

func (pt *porter) convert(p string) ([]byte, error) {
	raw, err := pt.ref.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if !pvf.IsBinaryScript(raw) {
		return pt.convertText(p, raw)
	}
	tokens, tail, err := decodeScript(raw)
	if err != nil {
		return nil, err
	}
	refStr := tableStr(pt.ref.StringTable())
	if isANI(p) && !pt.tx.keepsScriptANI(p) {
		return pt.tx.compileANI(p, renderTokens(tokens, refStr, pt.ref.StringView()))
	}
	view := pt.tx.w.StringView()

	out := make([]pvf.Token, 0, len(tokens))
	var bad []string
	for i := 0; i < len(tokens); i++ {
		t := tokens[i]
		if t.Type == pvf.TokenStringLinkIndex && i+1 < len(tokens) && tokens[i+1].Type == pvf.TokenStringLink {

			key, _ := refStr(tokens[i+1].Value)
			want, inRef := pt.ref.StringView().Lookup(int(t.Int32()), key)
			have, inPrimary := view.Lookup(int(t.Int32()), key)
			if inRef && (!inPrimary || have != want) {
				id, err := pt.tx.intern(want)
				if err != nil {
					bad = append(bad, err.Error())
				}
				out = append(out, pvf.Token{Type: pvf.TokenString, Value: id})
				i++
				continue
			}
			if !inRef && !inPrimary {
				pt.res.warn("%q uses undefined localized string <%d::%s>", p, t.Int32(), key)
			}
		}
		if hasStringIndex(t.Type) {
			s, ok := refStr(t.Value)
			if !ok && t.Value == pvf.NkpiEmptyString {
				s, ok = "", true
			}
			if !ok {
				bad = append(bad, fmt.Sprintf("string index %d is out of range in the reference PVF", t.Value))
				continue
			}
			id, err := pt.tx.intern(s)
			if err != nil {
				bad = append(bad, err.Error())
				continue
			}
			t.Value = id
		}
		out = append(out, t)
	}
	if n := len(bad); n > 0 {
		const show = 5
		msg := strings.Join(bad[:min(n, show)], "; ")
		if n > show {
			msg += fmt.Sprintf("; and %d more", n-show)
		}
		return nil, errors.New(msg)
	}
	return encodeScript(out, tail), nil
}

func (pt *porter) convertText(p string, raw []byte) ([]byte, error) {
	refEnc := pt.ref.Encoding()
	if isBinaryAsset(raw) || refEnc == pt.tx.enc || !isKnownTextFile(p) {
		return raw, nil
	}
	enc, clean := pvf.DetectTextEncoding(raw, refEnc)
	if !clean || enc != refEnc {
		return raw, nil
	}
	text, err := pvf.DecodeText(raw, enc)
	if err != nil {
		return nil, err
	}
	if err := checkEncodable(text, pt.tx.enc); err != nil {
		return nil, err
	}
	return pvf.EncodeTextStrict(text, pt.tx.enc)
}

func (pt *porter) sameContent(p string) bool {
	ours, err1 := pt.tx.read(p)
	theirs, err2 := pt.ref.ReadFile(p)
	if err1 != nil || err2 != nil {
		return false
	}
	a, okA := differ{str: pt.tx.str, enc: pt.tx.enc}.text(p, ours, pt.tx.w.StringView())
	b, okB := differ{str: tableStr(pt.ref.StringTable()), enc: pt.ref.Encoding()}.text(p, theirs, pt.ref.StringView())
	if !okA || !okB {
		return string(ours) == string(theirs)
	}
	return a == b
}

func (pt *porter) register(primaryIdx, refIdx *index.Index, newCode *int32) error {
	docs := make(map[string]*lstDoc)
	registered := false
	for _, p := range pt.res.Copied {
		isTarget := p == pt.res.TargetPath
		item, ok := refIdx.LookupByPath(p)
		if !ok {
			continue
		}
		if _, ok := refIdx.Registry(item.Registry); !ok {
			continue
		}
		reg, ok := primaryIdx.Registry(item.Registry)
		if !ok {
			pt.res.warn("%q is registered in %q in the reference PVF, but the primary PVF has no such registry", p, item.Registry)
			continue
		}
		d := docs[reg.LstPath]
		if d == nil {
			var err error
			if d, err = pt.tx.openLst(reg.LstPath); err != nil {
				return err
			}
			docs[reg.LstPath] = d
		}
		rel, err := lstRelPath(d.path, p)
		if err != nil {
			pt.res.warn("%v", err)
			continue
		}

		code := item.Code
		current, already := d.codeOf(p)
		occupant, taken := d.lookup(code)
		if !isTarget {
			switch {
			case already && current == code:
			case already:
				pt.res.warn("dependency %q has code %d here but %d in the reference PVF; references by code need checking", p, current, code)
			case taken:
				pt.res.warn("dependency %q was not registered: its code %d belongs to %q here; references by code need remapping", p, code, d.fullPath(occupant))
			default:
				d.set(code, rel)
			}
			continue
		}

		registered = true
		pt.res.LstPath, pt.res.RefCode = d.path, item.Code
		switch {
		case newCode != nil:
			if *newCode < 0 {
				return fmt.Errorf("invalid code %d", *newCode)
			}
			code = *newCode
			if rel, taken := d.lookup(code); taken && d.fullPath(rel) != p {
				used, _, _ := pt.tx.usedCodes(d)
				free, _ := freeCode(used, code)
				return fmt.Errorf("code %d is already registered to %q in %q (next free: %d)", code, d.fullPath(rel), d.path, free)
			}
			if already && current != code {
				pt.res.warn("%q was already registered as %d and now also has code %d", p, current, code)
			}
		case already:
			code = current
		default:
			used, shared, _ := pt.tx.usedCodes(d)
			if used[code] || shared[code] {
				for c := range shared {
					used[c] = true
				}
				if code, err = freeCode(used, item.Code); err != nil {
					return err
				}
				pt.res.warn("code %d is taken in the primary PVF; %q is registered as %d", item.Code, p, code)
			}
		}
		if cur, ok := d.lookup(code); !ok || d.fullPath(cur) != p {
			d.set(code, rel)
		}
		pt.res.Code, pt.res.CodeRemapped = code, code != item.Code
	}
	if newCode != nil && !registered {
		return fmt.Errorf("%q is not registered in a .lst known to both PVFs, so code %d cannot be applied", pt.res.TargetPath, *newCode)
	}
	for _, lst := range sortedKeys(docs) {
		if err := pt.tx.saveLst(docs[lst]); err != nil {
			return err
		}
	}
	return nil
}
