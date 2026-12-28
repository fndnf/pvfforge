package gui

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed icon_macos.png
var appIconMacPNG []byte

//go:embed icon_compact.png
var appIconCompactPNG []byte

var (
	appIconBitmapOnce sync.Once
	appIconBitmapVal  *ui.Bitmap
)

func appIconBitmap() *ui.Bitmap {
	appIconBitmapOnce.Do(func() {
		if bmp, err := ui.DecodeBitmap(appIconCompactPNG); err == nil {
			appIconBitmapVal = bmp
		}
	})
	return appIconBitmapVal
}
