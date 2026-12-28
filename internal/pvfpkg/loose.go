package pvfpkg

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"pvfforge/internal/npk"
	"pvfforge/internal/pvf"
)

const (
	maxLooseDocChars = 8192
	maxLooseFiles    = 4096
)

// LooseScanReport summarizes an unstructured community folder or .zip archive
// so either a user or an AI Agent can inspect author notes, inferred PVF paths,
// parsed .lst snippets, client assets, and ambiguities before packing.
type LooseScanReport struct {
	InputPath    string            `json:"input_path"`
	IsZip        bool              `json:"is_zip,omitempty"`
	IsNativePkg  bool              `json:"is_native_pkg,omitempty"`
	PVFFiles     []LoosePVFFile    `json:"pvf_files,omitempty"`
	LstSnippets  []LooseLstEntry   `json:"lst_snippets,omitempty"`
	Docs         []LooseDoc        `json:"docs,omitempty"`
	ClientAssets []LooseClientFile `json:"client_assets,omitempty"`
	OtherFiles   []string          `json:"other_files,omitempty"`
	Ambiguities  []string          `json:"ambiguities,omitempty"`
}

// LoosePVFFile describes one candidate PVF script or text file found in a loose pack.
type LoosePVFFile struct {
	SourcePath     string     `json:"source_path"`
	SuggestedPath  string     `json:"suggested_path"`
	PathConfident  bool       `json:"path_confident"`
	Format         FileFormat `json:"format"`
	Registry       string     `json:"registry,omitempty"`
	SuggestedCode  int32      `json:"suggested_code,omitempty"`
	ItemName       string     `json:"item_name,omitempty"`
	Encoding       string     `json:"encoding,omitempty"`
	MissingHeader  bool       `json:"missing_header,omitempty"`
	HasComments    bool       `json:"has_comments,omitempty"`
	Size           int        `json:"size"`
}

// LooseLstEntry is a code -> path mapping parsed from a .lst or code-list text file.
type LooseLstEntry struct {
	SourcePath string `json:"source_path"`
	Registry   string `json:"registry,omitempty"`
	Code       int32  `json:"code"`
	RelPath    string `json:"rel_path"`
}

// LooseDoc holds decoded UTF-8 text from README / 说明.txt / 教程.txt files.
type LooseDoc struct {
	SourcePath string `json:"source_path"`
	Encoding   string `json:"encoding,omitempty"`
	Content    string `json:"content"`
	Truncated  bool   `json:"truncated,omitempty"`
}

// LooseClientFile describes a client .img, .npk, or audio file found in a loose pack.
type LooseClientFile struct {
	SourcePath     string   `json:"source_path"`
	Kind           string   `json:"kind"` // "img", "npk", "sound"
	SuggestedPath  string   `json:"suggested_path,omitempty"`
	ContainedIMGs  []string `json:"contained_imgs,omitempty"`
	Size           int      `json:"size"`
}

// LooseFileOverride lets an Agent or user remap or skip a specific source file.
type LooseFileOverride struct {
	SourcePath string `json:"source_path" req:"true" doc:"Relative source path reported by scan."`
	TargetPath string `json:"target_path,omitempty" doc:"Target PVF virtual path, e.g. equipment/weapon/my_sword.equ."`
	Skip       bool   `json:"skip,omitempty" doc:"Exclude this file from the generated package."`
}

// PackLooseRequest configures converting a loose directory or .zip into a standard .pvfpkg.zip.
type PackLooseRequest struct {
	InputPath     string              `json:"input_path"`
	OutPath       string              `json:"out_path"`
	ID            string              `json:"id,omitempty"`
	Name          string              `json:"name,omitempty"`
	Version       string              `json:"version,omitempty"`
	Category      string              `json:"category,omitempty"`
	Author        string              `json:"author,omitempty"`
	Description   string              `json:"description,omitempty"`
	Tags          []string            `json:"tags,omitempty"`
	FileOverrides []LooseFileOverride `json:"file_overrides,omitempty"`
	Entries       []EntrySpec         `json:"entries,omitempty"`
	TextPatches   []TextPatchSpec     `json:"text_patches,omitempty"`
	UnpackNPK     *bool               `json:"unpack_npk,omitempty"`     // default true
	StripComments *bool               `json:"strip_comments,omitempty"` // default true
}

// PackLooseResult reports the created .pvfpkg.zip alongside scan details and warnings.
type PackLooseResult struct {
	OutPath     string          `json:"out_path"`
	ArchiveSize int64           `json:"archive_size"`
	Manifest    Manifest        `json:"manifest"`
	Scan        LooseScanReport `json:"scan"`
	Warnings    []string        `json:"warnings,omitempty"`
}

var knownPVFRoots = []string{
	"equipment", "stackable", "aicharacter", "appendage", "passiveobject",
	"monster", "npc", "skill", "creature", "dungeon", "map", "n_quest",
	"etc", "sqr", "character", "particle", "effect", "town", "itemshop",
	"pvp_mission", "worldmap", "region",
}

var pvfScriptExts = map[string]bool{
	".equ": true, ".stk": true, ".aic": true, ".ai": true, ".key": true,
	".apd": true, ".obj": true, ".ani": true, ".act": true, ".atk": true,
	".cre": true, ".mob": true, ".npc": true, ".skl": true, ".qst": true,
	".dgn": true, ".map": true, ".shp": true, ".etc": true, ".ptl": true,
	".als": true, ".lay": true, ".chr": true, ".twn": true,
}

var pvfTextExts = map[string]bool{
	".nut": true, ".str": true,
}

var registeredExtToRegistry = map[string]struct {
	registry string
	lstPath  string
	prefix   string
}{
	".equ": {"equipment", "equipment/equipment.lst", "equipment/custom"},
	".stk": {"stackable", "stackable/stackable.lst", "stackable/custom"},
	".aic": {"aicharacter", "aicharacter/aicharacter.lst", "aicharacter/custom"},
	".apd": {"appendage", "appendage/appendage.lst", "appendage/custom"},
	".obj": {"passiveobject", "passiveobject/passiveobject.lst", "passiveobject/custom"},
	".cre": {"creature", "creature/creature.lst", "creature/custom"},
	".mob": {"monster", "monster/monster.lst", "monster/custom"},
	".npc": {"npc", "npc/npc.lst", "npc/custom"},
	".qst": {"quest", "n_quest/quest.lst", "n_quest/custom"},
	".dgn": {"dungeon", "dungeon/dungeon.lst", "dungeon/custom"},
	".map": {"map", "map/map.lst", "map/custom"},
}

type looseItem struct {
	relPath string
	data    []byte
}

func readLooseInput(inputPath string) ([]looseItem, bool, error) {
	st, err := os.Stat(inputPath)
	if err != nil {
		return nil, false, err
	}
	if !st.IsDir() {
		if !strings.HasSuffix(strings.ToLower(inputPath), ".zip") {
			return nil, false, fmt.Errorf("%q must be a directory or a .zip archive", inputPath)
		}
		zr, err := zip.OpenReader(inputPath)
		if err != nil {
			return nil, true, fmt.Errorf("open zip %q: %w", inputPath, err)
		}
		defer zr.Close()
		var items []looseItem
		var total int64
		for _, zf := range zr.File {
			if zf.FileInfo().IsDir() || shouldIgnoreLooseEntry(zf.Name) {
				continue
			}
			if len(items) >= maxLooseFiles {
				return nil, true, fmt.Errorf("archive exceeds %d files", maxLooseFiles)
			}
			rel := normalizeLooseRel(zf.Name)
			if rel == "" {
				continue
			}
			data, err := readZipFileLimited(zf, &total)
			if err != nil {
				return nil, true, err
			}
			items = append(items, looseItem{relPath: rel, data: data})
		}
		return items, true, nil
	}

	var items []looseItem
	var total int64
	err = filepath.WalkDir(inputPath, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(inputPath, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel != "." && shouldIgnoreLooseEntry(rel) {
				return filepath.SkipDir
			}
			return nil
		}
		if shouldIgnoreLooseEntry(rel) {
			return nil
		}
		if len(items) >= maxLooseFiles {
			return fmt.Errorf("directory exceeds %d files", maxLooseFiles)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Size() > maxSingleFileBytes || total+info.Size() > maxTotalBytes {
			return fmt.Errorf("file %q exceeds loose pack size limit", rel)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		total += int64(len(data))
		items = append(items, looseItem{relPath: normalizeLooseRel(rel), data: data})
		return nil
	})
	return items, false, err
}

func shouldIgnoreLooseEntry(name string) bool {
	s := strings.ReplaceAll(name, "\\", "/")
	for _, seg := range strings.Split(s, "/") {
		low := strings.ToLower(seg)
		if low == "__macosx" || low == ".ds_store" || low == "thumbs.db" || low == ".git" {
			return true
		}
	}
	return false
}

func normalizeLooseRel(name string) string {
	s := strings.TrimSpace(strings.ReplaceAll(name, "\\", "/"))
	s = strings.TrimLeft(s, "/")
	parts := strings.Split(s, "/")
	out := make([]string, 0, len(parts))
	for _, seg := range parts {
		if seg == "" || seg == "." || seg == ".." {
			continue
		}
		out = append(out, seg)
	}
	return strings.Join(out, "/")
}

// ScanLoose analyzes an unstructured community directory or .zip archive and
// returns a structured report suitable for human review or AI Agent inspection.
func ScanLoose(inputPath string) (*LooseScanReport, error) {
	items, isZip, err := readLooseInput(inputPath)
	if err != nil {
		return nil, err
	}
	report, _ := analyzeLooseItems(inputPath, isZip, items)
	return report, nil
}

func analyzeLooseItems(inputPath string, isZip bool, items []looseItem) (*LooseScanReport, map[string][]byte) {
	rep := &LooseScanReport{
		InputPath: inputPath,
		IsZip:     isZip,
	}
	rawBySrc := make(map[string][]byte, len(items))
	for _, it := range items {
		rawBySrc[it.relPath] = it.data
		if strings.EqualFold(it.relPath, ManifestFile) {
			rep.IsNativePkg = true
		}
	}

	if rep.IsNativePkg {
		rep.Ambiguities = append(rep.Ambiguities, "archive already contains manifest.json (it is a standard .pvfpkg.zip; use pkg inspect / pkg import directly)")
		return rep, rawBySrc
	}

	slices.SortFunc(items, func(a, b looseItem) int { return strings.Compare(a.relPath, b.relPath) })

	for _, it := range items {
		ext := strings.ToLower(path.Ext(it.relPath))
		switch {
		case pvfScriptExts[ext]:
			rep.PVFFiles = append(rep.PVFFiles, inspectLooseScript(it.relPath, it.data))
		case pvfTextExts[ext]:
			rep.PVFFiles = append(rep.PVFFiles, inspectLooseText(it.relPath, it.data))
		case ext == ".lst":
			text, _ := decodeLooseText(it.data)
			rep.LstSnippets = append(rep.LstSnippets, parseLooseLstSnippet(it.relPath, text)...)
		case ext == ".img":
			rep.ClientAssets = append(rep.ClientAssets, LooseClientFile{
				SourcePath:    it.relPath,
				Kind:          "img",
				SuggestedPath: inferClientImgPath(it.relPath),
				Size:          len(it.data),
			})
		case ext == ".npk":
			imgs := listNPKBytesIMGs(it.data)
			rep.ClientAssets = append(rep.ClientAssets, LooseClientFile{
				SourcePath:    it.relPath,
				Kind:          "npk",
				ContainedIMGs: imgs,
				Size:          len(it.data),
			})
		case ext == ".ogg" || ext == ".wav" || ext == ".mp3":
			rep.ClientAssets = append(rep.ClientAssets, LooseClientFile{
				SourcePath:    it.relPath,
				Kind:          "sound",
				SuggestedPath: strings.ToLower(it.relPath),
				Size:          len(it.data),
			})
		case ext == ".txt" || ext == ".md":
			text, enc := decodeLooseText(it.data)
			// Check if this txt file also contains .lst code lines.
			if snippets := parseLooseLstSnippet(it.relPath, text); len(snippets) > 0 {
				rep.LstSnippets = append(rep.LstSnippets, snippets...)
			}
			truncated := false
			if rs := []rune(text); len(rs) > maxLooseDocChars {
				text = string(rs[:maxLooseDocChars]) + "\n...(truncated)"
				truncated = true
			}
			rep.Docs = append(rep.Docs, LooseDoc{
				SourcePath: it.relPath,
				Encoding:   string(enc),
				Content:    text,
				Truncated:  truncated,
			})
		default:
			rep.OtherFiles = append(rep.OtherFiles, it.relPath)
		}
	}

	// Match parsed .lst snippets to discovered PVF files so codes and exact paths
	// are recovered automatically whenever the author shipped a .lst or 代码.txt.
	for i := range rep.PVFFiles {
		f := &rep.PVFFiles[i]
		for _, sn := range rep.LstSnippets {
			if matchLooseLst(f, sn) {
				f.SuggestedCode = sn.Code
				if sn.Registry != "" {
					f.Registry = sn.Registry
				}
				if regInfo, ok := registeredExtToRegistry[strings.ToLower(path.Ext(f.SourcePath))]; ok && sn.RelPath != "" {
					root := strings.Split(regInfo.lstPath, "/")[0]
					cand := pvf.NormalizePath(root + "/" + sn.RelPath)
					if cand != "" && !strings.Contains(cand, "..") {
						f.SuggestedPath = cand
						f.PathConfident = true
					}
				}
				break
			}
		}
	}

	// Collect actionable ambiguities for human / AI Agent review.
	unconfident := 0
	missingCode := 0
	hasNut := false
	for _, f := range rep.PVFFiles {
		if !f.PathConfident {
			unconfident++
		}
		if f.Registry != "" && f.SuggestedCode == 0 {
			missingCode++
		}
		if strings.HasSuffix(f.SuggestedPath, ".nut") {
			hasNut = true
		}
	}
	if unconfident > 0 {
		rep.Ambiguities = append(rep.Ambiguities, fmt.Sprintf("%d file(s) lack an explicit PVF root folder and were placed under */custom/ (review suggested_path)", unconfident))
	}
	if missingCode > 0 {
		rep.Ambiguities = append(rep.Ambiguities, fmt.Sprintf("%d registered item(s) have no explicit .lst code (placeholder codes will be assigned and auto-remapped on import)", missingCode))
	}
	if hasNut {
		rep.Ambiguities = append(rep.Ambiguities, "pack contains .nut script(s); inspect docs for sqr/loadstate.nut sq_RunScript(...) hook instructions and supply text_patches if needed")
	}
	if len(rep.Docs) > 0 {
		rep.Ambiguities = append(rep.Ambiguities, fmt.Sprintf("pack contains %d instruction/readme doc(s); review docs[] for manual install steps or cross-file codes", len(rep.Docs)))
	}
	return rep, rawBySrc
}

func inspectLooseScript(srcPath string, raw []byte) LoosePVFFile {
	ext := strings.ToLower(path.Ext(srcPath))
	suggested, confident := inferPVFPath(srcPath, ext)
	info := LoosePVFFile{
		SourcePath:    srcPath,
		SuggestedPath: suggested,
		PathConfident: confident,
		Format:        FormatScript,
		Size:          len(raw),
	}
	if reg, ok := registeredExtToRegistry[ext]; ok {
		info.Registry = reg.registry
	}
	if pvf.IsBinaryScript(raw) {
		info.Format = FormatBinary
		return info
	}
	text, enc := decodeLooseText(raw)
	info.Encoding = string(enc)
	trimmed := strings.TrimSpace(strings.TrimPrefix(text, "\ufeff"))
	if len(trimmed) < len("#pvf_file") || !strings.EqualFold(trimmed[:len("#pvf_file")], "#pvf_file") {
		info.MissingHeader = true
	}
	info.HasComments = hasLineComment(text)
	info.ItemName = extractScriptNameField(text)
	return info
}

func inspectLooseText(srcPath string, raw []byte) LoosePVFFile {
	ext := strings.ToLower(path.Ext(srcPath))
	suggested, confident := inferPVFPath(srcPath, ext)
	_, enc := decodeLooseText(raw)
	return LoosePVFFile{
		SourcePath:    srcPath,
		SuggestedPath: suggested,
		PathConfident: confident,
		Format:        FormatText,
		Encoding:      string(enc),
		Size:          len(raw),
	}
}

func inferPVFPath(srcPath, ext string) (string, bool) {
	norm := strings.ToLower(strings.ReplaceAll(srcPath, "\\", "/"))
	parts := strings.Split(norm, "/")
	for i, seg := range parts {
		if slices.Contains(knownPVFRoots, seg) && i < len(parts)-1 {
			cand := sanitizePVFPath(strings.Join(parts[i:], "/"))
			if cand != "" {
				return cand, true
			}
		}
	}
	base := sanitizeASCIIFilename(path.Base(norm), ext)
	if reg, ok := registeredExtToRegistry[ext]; ok {
		return reg.prefix + "/" + base, false
	}
	if ext == ".nut" {
		return "sqr/custom/" + base, false
	}
	return "custom/" + base, false
}

func sanitizePVFPath(p string) string {
	norm := pvf.NormalizePath(p)
	if norm == "" {
		return ""
	}
	if raw, err := pvf.EncodeFileName(norm); err == nil && pvf.DecodeFileName(raw) == norm {
		return norm
	}
	ext := path.Ext(norm)
	dir := path.Dir(norm)
	base := sanitizeASCIIFilename(path.Base(norm), ext)
	if dir == "." || dir == "" {
		return base
	}
	segs := strings.Split(dir, "/")
	for i, seg := range segs {
		segs[i] = SanitizeID(seg)
	}
	return strings.Join(segs, "/") + "/" + base
}

func sanitizeASCIIFilename(base, ext string) string {
	stem := strings.TrimSuffix(base, ext)
	clean := SanitizeID(stem)
	if clean == "pvf-package" {
		sum := sha256Hex([]byte(base))
		clean = "item_" + sum[:8]
	}
	return clean + strings.ToLower(ext)
}

func inferClientImgPath(srcPath string) string {
	norm := npk.NormalizeImagePath(srcPath)
	if idx := strings.Index(norm, "sprite/"); idx >= 0 {
		return norm[idx:]
	}
	return "sprite/" + norm
}

var lstLineRe = regexp.MustCompile(`^\s*(\d{1,10})\s+` + "`?" + `([^` + "`" + `\r\n\t]+?\.([a-zA-Z]{2,4}))` + "`?" + `\s*$`)

func parseLooseLstSnippet(srcPath, text string) []LooseLstEntry {
	var out []LooseLstEntry
	defaultReg := ""
	lowSrc := strings.ToLower(path.Base(srcPath))
	for _, r := range []string{"equipment", "stackable", "aicharacter", "appendage", "passiveobject", "creature", "monster", "npc", "quest", "dungeon", "map"} {
		if strings.Contains(lowSrc, r) {
			defaultReg = r
			break
		}
	}
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		m := lstLineRe.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		code64, err := strconv.ParseInt(m[1], 10, 32)
		if err != nil || code64 <= 0 {
			continue
		}
		rel := pvf.NormalizePath(strings.Trim(m[2], "`\"' "))
		ext := "." + strings.ToLower(m[3])
		reg := defaultReg
		if rinfo, ok := registeredExtToRegistry[ext]; ok {
			reg = rinfo.registry
		}
		if reg == "" {
			continue
		}
		out = append(out, LooseLstEntry{
			SourcePath: srcPath,
			Registry:   reg,
			Code:       int32(code64),
			RelPath:    rel,
		})
	}
	return out
}

func matchLooseLst(f *LoosePVFFile, sn LooseLstEntry) bool {
	if sn.Registry != "" && f.Registry != "" && sn.Registry != f.Registry {
		return false
	}
	rel := strings.ToLower(sn.RelPath)
	src := strings.ToLower(strings.ReplaceAll(f.SourcePath, "\\", "/"))
	sug := strings.ToLower(f.SuggestedPath)
	return strings.HasSuffix(src, "/"+rel) || src == rel ||
		strings.HasSuffix(sug, "/"+rel) ||
		strings.EqualFold(path.Base(src), path.Base(rel))
}

func extractScriptNameField(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		if strings.EqualFold(strings.TrimSpace(lines[i]), "[name]") {
			for j := i + 1; j < len(lines) && j <= i+3; j++ {
				l := strings.TrimSpace(lines[j])
				if l == "" {
					continue
				}
				if strings.HasPrefix(l, "`") {
					if end := strings.IndexByte(l[1:], '`'); end >= 0 {
						return l[1 : 1+end]
					}
				}
				break
			}
		}
	}
	return ""
}

func decodeLooseText(raw []byte) (string, pvf.Encoding) {
	if len(raw) == 0 {
		return "", pvf.EncodingUTF8
	}
	if bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) && utf8.Valid(raw[3:]) {
		return string(raw[3:]), pvf.EncodingUTF8
	}
	if utf8.Valid(raw) {
		return string(raw), pvf.EncodingUTF8
	}
	for _, enc := range []pvf.Encoding{pvf.EncodingCN, pvf.EncodingTW, pvf.EncodingKR, pvf.EncodingJP} {
		s, err := pvf.DecodeText(raw, enc)
		if err == nil && utf8.ValidString(s) && !strings.ContainsRune(s, unicode.ReplacementChar) {
			return s, enc
		}
	}
	enc := pvf.DetectEncoding([][]byte{raw})
	s, _ := pvf.DecodeText(raw, enc)
	return s, enc
}

func hasLineComment(text string) bool {
	inQuote := false
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		stripped, nextQuote := stripLineCommentRespectingBackticks(line, inQuote)
		if stripped != line {
			return true
		}
		inQuote = nextQuote
	}
	return false
}

// cleanLooseScript normalizes UTF-8 text from loose community scripts:
// ensures #PVF_File header and optionally strips // comments outside backticks.
func cleanLooseScript(text string, stripComments bool) string {
	text = strings.TrimPrefix(text, "\ufeff")
	norm := strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	lines := strings.Split(norm, "\n")
	out := make([]string, 0, len(lines)+1)
	hasHeader := false
	inQuote := false
	for _, line := range lines {
		if !inQuote && strings.EqualFold(strings.TrimSpace(line), "#pvf_file") {
			hasHeader = true
			out = append(out, "#PVF_File")
			continue
		}
		if stripComments {
			line, inQuote = stripLineCommentRespectingBackticks(line, inQuote)
		} else {
			if strings.Count(line, "`")%2 == 1 {
				inQuote = !inQuote
			}
		}
		out = append(out, line)
	}
	if !hasHeader {
		out = append([]string{"#PVF_File", ""}, out...)
	}
	return strings.Join(out, "\r\n") + "\r\n"
}

func stripLineCommentRespectingBackticks(line string, inQuote bool) (string, bool) {
	for i := 0; i < len(line); i++ {
		if line[i] == '`' {
			inQuote = !inQuote
			continue
		}
		if !inQuote && line[i] == '/' && i+1 < len(line) && line[i+1] == '/' {
			return strings.TrimRight(line[:i], " \t"), false
		}
	}
	return line, inQuote
}

func listNPKBytesIMGs(data []byte) []string {
	entries, err := readNPKFromBytes(data)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Path)
	}
	return out
}

func readNPKFromBytes(data []byte) ([]npk.RawEntry, error) {
	tmp, err := os.CreateTemp("", "pvfforge-loose-*.npk")
	if err != nil {
		return nil, err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return nil, err
	}
	if err := tmp.Close(); err != nil {
		return nil, err
	}
	entries, err := npk.ReadNPKIndex(tmpPath)
	if err != nil {
		return nil, err
	}
	out := make([]npk.RawEntry, 0, len(entries))
	for _, e := range entries {
		raw, err := npk.ReadNPKEntryData(e)
		if err != nil {
			continue
		}
		out = append(out, npk.RawEntry{
			Path: npk.NormalizeImagePath(e.Name),
			Data: raw,
		})
	}
	return out, nil
}

// PackLoose converts a loose community folder or .zip archive into a verified
// canonical .pvfpkg.zip package, applying any Agent- or user-provided overrides.
func PackLoose(req PackLooseRequest) (*PackLooseResult, error) {
	if strings.TrimSpace(req.InputPath) == "" {
		return nil, errors.New("input_path is required")
	}
	if strings.TrimSpace(req.OutPath) == "" {
		return nil, errors.New("out_path is required")
	}
	items, isZip, err := readLooseInput(req.InputPath)
	if err != nil {
		return nil, err
	}
	scan, rawBySrc := analyzeLooseItems(req.InputPath, isZip, items)
	if scan.IsNativePkg {
		return nil, errors.New("input is already a standard .pvfpkg.zip archive; import it directly")
	}

	overrideBySrc := make(map[string]LooseFileOverride, len(req.FileOverrides))
	for _, ov := range req.FileOverrides {
		overrideBySrc[normalizeLooseRel(ov.SourcePath)] = ov
	}

	stripComments := req.StripComments == nil || *req.StripComments
	unpackNPK := req.UnpackNPK == nil || *req.UnpackNPK

	pkg := &Package{
		Manifest: Manifest{
			FormatVersion: FormatVersion,
			ID:            strings.TrimSpace(req.ID),
			Name:          strings.TrimSpace(req.Name),
			Version:       strings.TrimSpace(req.Version),
			Category:      strings.TrimSpace(req.Category),
			Author:        strings.TrimSpace(req.Author),
			Description:   strings.TrimSpace(req.Description),
			Tags:          slices.Clone(req.Tags),
			CreatedAt:     time.Now().UTC(),
			TextPatches:   slices.Clone(req.TextPatches),
		},
		Files:        make(map[string][]byte),
		ClientAssets: make(map[string][]byte),
	}

	var warnings []string
	usedTargetPath := make(map[string]bool)

	// Index explicit EntrySpecs provided by the caller/Agent.
	explicitEntryByPath := make(map[string]EntrySpec, len(req.Entries))
	for _, e := range req.Entries {
		normPath, err := ValidateSafePath(e.Path)
		if err != nil {
			return nil, fmt.Errorf("entries path %q: %w", e.Path, err)
		}
		e.Path = normPath
		explicitEntryByPath[normPath] = e
	}

	nextPlaceholderCode := int32(900001)
	usedCodeByReg := make(map[string]map[int32]bool)
	allocCode := func(reg string, preferred int32) int32 {
		if usedCodeByReg[reg] == nil {
			usedCodeByReg[reg] = make(map[int32]bool)
		}
		if preferred > 0 && !usedCodeByReg[reg][preferred] {
			usedCodeByReg[reg][preferred] = true
			return preferred
		}
		for usedCodeByReg[reg][nextPlaceholderCode] {
			nextPlaceholderCode++
		}
		c := nextPlaceholderCode
		nextPlaceholderCode++
		usedCodeByReg[reg][c] = true
		return c
	}

	var roots []string
	firstItemName := ""

	for _, f := range scan.PVFFiles {
		targetPath := f.SuggestedPath
		if ov, ok := overrideBySrc[f.SourcePath]; ok {
			if ov.Skip {
				continue
			}
			if strings.TrimSpace(ov.TargetPath) != "" {
				targetPath = ov.TargetPath
			}
		}
		normTarget, err := ValidateSafePath(targetPath)
		if err != nil {
			return nil, fmt.Errorf("target path for %q: %w", f.SourcePath, err)
		}
		if usedTargetPath[normTarget] {
			return nil, fmt.Errorf("duplicate target PVF path %q (from %q); pass file_overrides to disambiguate", normTarget, f.SourcePath)
		}
		usedTargetPath[normTarget] = true

		raw := rawBySrc[f.SourcePath]
		var payload []byte
		format := f.Format
		switch format {
		case FormatScript:
			text, _ := decodeLooseText(raw)
			cleaned := cleanLooseScript(text, stripComments)
			payload = []byte(cleaned)
		case FormatText:
			text, _ := decodeLooseText(raw)
			payload = []byte(text)
		default:
			payload = append([]byte(nil), raw...)
		}

		pkg.Files[normTarget] = payload
		pkg.Manifest.Files = append(pkg.Manifest.Files, FileSpec{
			Path:   normTarget,
			Format: format,
		})

		if firstItemName == "" && f.ItemName != "" {
			firstItemName = f.ItemName
		}

		if e, hasExplicit := explicitEntryByPath[normTarget]; hasExplicit {
			if e.Code <= 0 {
				e.Code = allocCode(e.Registry, 0)
			} else {
				allocCode(e.Registry, e.Code)
			}
			pkg.Manifest.Entries = append(pkg.Manifest.Entries, e)
			roots = append(roots, normTarget)
		} else if f.Registry != "" {
			ext := strings.ToLower(path.Ext(normTarget))
			lstPath := ""
			if rinfo, ok := registeredExtToRegistry[ext]; ok {
				lstPath = rinfo.lstPath
			}
			code := allocCode(f.Registry, f.SuggestedCode)
			if f.SuggestedCode == 0 {
				warnings = append(warnings, fmt.Sprintf("assigned placeholder code %d for %q (%s); target PVF import will auto-remap if needed", code, normTarget, f.Registry))
			}
			pkg.Manifest.Entries = append(pkg.Manifest.Entries, EntrySpec{
				Registry: f.Registry,
				LstPath:  lstPath,
				Code:     code,
				Path:     normTarget,
				Name:     f.ItemName,
			})
			roots = append(roots, normTarget)
		}
	}

	// Bundle client .img assets (and optionally unpack .npk archives into .img assets).
	for _, ca := range scan.ClientAssets {
		if ov, ok := overrideBySrc[ca.SourcePath]; ok && ov.Skip {
			continue
		}
		raw := rawBySrc[ca.SourcePath]
		switch ca.Kind {
		case "img":
			target := ca.SuggestedPath
			if _, exists := pkg.ClientAssets[target]; !exists {
				pkg.ClientAssets[target] = append([]byte(nil), raw...)
				pkg.Manifest.ClientAssets = append(pkg.Manifest.ClientAssets, ClientAssetSpec{Path: target, Kind: "img"})
				pkg.Manifest.RequiredClientImages = append(pkg.Manifest.RequiredClientImages, target)
			}
		case "npk":
			if unpackNPK {
				imgs, err := readNPKFromBytes(raw)
				if err != nil {
					warnings = append(warnings, fmt.Sprintf("could not unpack NPK %q: %v", ca.SourcePath, err))
					continue
				}
				for _, img := range imgs {
					target := img.Path
					if !strings.HasPrefix(target, "sprite/") {
						target = "sprite/" + target
					}
					if _, exists := pkg.ClientAssets[target]; !exists {
						pkg.ClientAssets[target] = img.Data
						pkg.Manifest.ClientAssets = append(pkg.Manifest.ClientAssets, ClientAssetSpec{Path: target, Kind: "img"})
						pkg.Manifest.RequiredClientImages = append(pkg.Manifest.RequiredClientImages, target)
					}
				}
			}
		case "sound":
			target := ca.SuggestedPath
			if _, exists := pkg.ClientAssets[target]; !exists {
				pkg.ClientAssets[target] = append([]byte(nil), raw...)
				pkg.Manifest.ClientAssets = append(pkg.Manifest.ClientAssets, ClientAssetSpec{Path: target, Kind: "sound"})
				pkg.Manifest.RequiredClientSounds = append(pkg.Manifest.RequiredClientSounds, target)
			}
		}
	}

	pkg.Manifest.Roots = roots
	if pkg.Manifest.Name == "" {
		if firstItemName != "" {
			pkg.Manifest.Name = firstItemName
		} else {
			base := strings.TrimSuffix(filepath.Base(req.InputPath), filepath.Ext(req.InputPath))
			pkg.Manifest.Name = base
		}
	}
	if pkg.Manifest.ID == "" {
		base := strings.TrimSuffix(filepath.Base(req.InputPath), filepath.Ext(req.InputPath))
		pkg.Manifest.ID = SanitizeID(base)
	}
	if pkg.Manifest.Version == "" {
		pkg.Manifest.Version = "1.0.0"
	}
	if pkg.Manifest.Category == "" {
		pkg.Manifest.Category = inferLooseCategory(pkg.Manifest.Files, pkg.Files)
	}
	if len(scan.Docs) > 0 && pkg.Manifest.Description == "" {
		pkg.Manifest.Description = fmt.Sprintf("Converted from loose pack (%s)", filepath.Base(req.InputPath))
	}

	rawZip, err := WriteZipBytes(pkg)
	if err != nil {
		return nil, err
	}
	canonical, err := ReadZipBytes(rawZip)
	if err != nil {
		return nil, err
	}
	if err := WriteZip(req.OutPath, canonical); err != nil {
		return nil, err
	}

	warnings = append(warnings, scan.Ambiguities...)
	return &PackLooseResult{
		OutPath:     req.OutPath,
		ArchiveSize: int64(len(rawZip)),
		Manifest:    canonical.Manifest,
		Scan:        *scan,
		Warnings:    warnings,
	}, nil
}

func inferLooseCategory(files []FileSpec, payloads map[string][]byte) string {
	hasEqu, hasStk, hasAIC, hasNut := false, false, false, false
	isGiftbox, isSet := false, false
	for _, f := range files {
		ext := strings.ToLower(path.Ext(f.Path))
		txt := strings.ToLower(string(payloads[f.Path]))
		switch ext {
		case ".aic":
			hasAIC = true
		case ".stk":
			hasStk = true
			if strings.Contains(txt, "[package data") || strings.Contains(txt, "[random list]") {
				isGiftbox = true
			}
			if strings.Contains(txt, "[summon apc]") || strings.Contains(txt, "[ai character]") {
				hasAIC = true
			}
		case ".equ":
			hasEqu = true
			if strings.Contains(txt, "[set item]") || strings.Contains(txt, "[set item master]") {
				isSet = true
			}
		case ".nut":
			hasNut = true
		}
	}
	switch {
	case isGiftbox:
		return "giftbox"
	case hasAIC:
		return "apc"
	case isSet:
		return "set"
	case hasEqu:
		return "equipment"
	case hasStk:
		return "stackable"
	case hasNut:
		return "script"
	default:
		return "mixed"
	}
}
