package index

import "pvfforge/internal/pvf"

type FileProvider interface {
	Entries() []*pvf.Entry
	Has(path string) bool
	ReadFile(path string) ([]byte, error)
	StringTable() *pvf.StringTable
	StringView() *pvf.StringView
	Encoding() pvf.Encoding
	FileCount() int
}
