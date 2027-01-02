package presenter

import (
	"testing"

	"pvfforge/internal/pvf"
)

func TestCompareSameScriptHandlesEmptyStringMarker(t *testing.T) {
	ctx := &compareContext{
		strs:    []string{"[name]", ""},
		refStrs: []string{"[name]", ""},
	}
	withMarker := pvf.EncodeTokens([]pvf.Token{
		{Type: pvf.TokenSection, Value: 0},
		{Type: pvf.TokenString, Value: pvf.NkpiEmptyString},
	})
	withEmptyIdx := pvf.EncodeTokens([]pvf.Token{
		{Type: pvf.TokenSection, Value: 0},
		{Type: pvf.TokenString, Value: 1},
	})

	if !ctx.sameScript(withMarker, withMarker) {
		t.Fatal("expected identical scripts with NkpiEmptyString to compare equal")
	}
	if ctx.sameScript(withMarker, withEmptyIdx) {
		t.Fatal("expected NkpiEmptyString and non-marker string index to compare unequal")
	}
}
