package workspace

import (
	"bytes"
	"fmt"
	"path"

	"pvfforge/internal/domain"
	"pvfforge/internal/pvf"
)

func isANI(filePath string) bool { return path.Ext(filePath) == ".ani" }

// scriptANIInBase reports whether the original PVF stores the animation as a token script. Only such
// files keep that format: the client crashes on token scripts where it expects a binary animation.
// NKPI archives store all animations as scripts.
func (w *Workspace) scriptANIInBase(filePath string) bool {
	if w.isNkpi() {
		return true
	}
	raw, err := w.base.ReadFile(filePath)
	return err == nil && pvf.IsBinaryScript(raw)
}

func (tx *txn) keepsScriptANI(filePath string) bool {
	if tx.w.isNkpi() {
		return true
	}
	if !tx.has(filePath) || !tx.w.scriptANIInBase(filePath) {
		return false
	}
	current, err := tx.read(filePath)
	return err == nil && pvf.IsBinaryScript(current)
}

// binaryANIText returns the text of a binary animation. ok is false for every other file.
func binaryANIText(filePath string, raw []byte, enc pvf.Encoding) (text, loss string, ok bool) {
	if !isANI(filePath) || !domain.IsBinaryANI(raw) {
		return "", "", false
	}
	anim, err := domain.ParseANI(raw, nil, nil, enc)
	if err != nil {
		return "", "", false
	}
	return domain.DecompileANI(anim), anim.TextLoss(), true
}

func (tx *txn) compileANI(filePath, text string) ([]byte, error) {
	data, errs := domain.CompileANI(text, tx.enc)
	if len(errs) > 0 {
		return nil, fmt.Errorf("the text cannot be stored as a binary .ani: %w", &ScriptError{Path: filePath, Errors: errs})
	}
	return data, nil
}

// encodeANIText encodes new text of an animation. handled is false when the general rules apply: to
// files that stay a script or plain text, and to damaged ones.
func (tx *txn) encodeANIText(filePath, text string, original []byte) (data []byte, handled bool, err error) {
	if !isANI(filePath) || tx.keepsScriptANI(filePath) {
		return nil, false, nil
	}
	if old, loss, ok := binaryANIText(filePath, original, tx.enc); ok {
		if unifyNewlines(text) == unifyNewlines(old) {
			return original, true, nil
		}
		if loss != "" {
			return nil, true, fmt.Errorf("%q is read-only as text, because its text is incomplete: %s; delete the file first to replace it", filePath, loss)
		}
	} else if len(original) > 0 && !pvf.IsBinaryScript(original) && (isBinaryAsset(original) || hasScriptHeader(string(original)) || !hasScriptHeader(text)) {
		return nil, false, nil
	}
	data, err = tx.compileANI(filePath, text)
	return data, true, err
}

// binaryANI converts a compiled script that is about to be stored as an animation to the binary format.
func (tx *txn) binaryANI(filePath string, data []byte) ([]byte, error) {
	if !isANI(filePath) || !pvf.IsBinaryScript(data) || tx.keepsScriptANI(filePath) {
		return data, nil
	}
	tokens, _, err := decodeScript(data)
	if err != nil {
		return nil, err
	}
	return tx.compileANI(filePath, renderTokens(tokens, tx.str, tx.w.StringView()))
}

// aniFormatProblem describes a new or changed animation in a format that the client cannot load.
func (w *Workspace) aniFormatProblem(filePath string, raw []byte) string {
	if !isANI(filePath) || w.scriptANIInBase(filePath) {
		return ""
	}
	switch {
	case pvf.IsBinaryScript(raw):
		return "animation is stored as a token script instead of a binary .ani; the client crashes when it loads it; stage its text again to convert it"
	case !domain.IsBinaryANI(raw) && !isBinaryAsset(raw) && (hasScriptHeader(string(raw)) || bytes.Contains(bytes.ToUpper(raw), []byte("[FRAME"))):
		if base, err := w.base.ReadFile(filePath); err != nil || domain.IsBinaryANI(base) {
			return "animation is stored as plain text instead of a binary .ani; delete the file and stage its text again to convert it"
		}
	}
	return ""
}
