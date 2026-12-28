//go:build ignore

// genicon generates macOS (.png, .iconset -> .icns), Windows (.ico, .syso for amd64/arm64),
// and embedded GUI icon PNGs from assets/icon/source.png.
//
// Usage: go run scripts/genicon.go
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"golang.org/x/image/draw"
)

func main() {
	srcPath := filepath.Join("assets", "icon", "source.png")
	srcImg, err := loadImage(srcPath)
	if err != nil {
		fatalf("load %s: %v", srcPath, err)
	}

	// 1. Render 1024x1024 macOS HIG squircle icon (824x824 body centered + subtle shadow & rim).
	mac1024 := renderMacOSIcon(srcImg, 1024)
	mustSavePNG(filepath.Join("assets", "icon", "appicon.png"), mac1024)

	// 2. Render 1024x1024 compact Win11/UI squircle icon (960x960 body, crisp rim, minimal margin).
	win1024 := renderCompactIcon(srcImg, 1024)

	// 3. Embedded GUI PNGs (256x256 for Dock/Window/TopBar).
	mac256 := resizeCatmull(mac1024, 256)
	win256 := resizeCatmull(win1024, 256)
	mustSavePNG(filepath.Join("internal", "gui", "icon_macos.png"), mac256)
	mustSavePNG(filepath.Join("internal", "gui", "icon_compact.png"), win256)

	// 4. Generate macOS .icns (via iconutil on macOS).
	if runtime.GOOS == "darwin" {
		if err := buildICNS(mac1024, filepath.Join("assets", "icon", "PvfForge.icns")); err != nil {
			fatalf("build icns: %v", err)
		}
		fmt.Println("generated assets/icon/PvfForge.icns")
	}

	// 5. Generate multi-resolution Windows .ico (16, 24, 32, 48, 64, 128, 256).
	icoSizes := []int{16, 24, 32, 48, 64, 128, 256}
	icoData, icoEntries := buildICO(win1024, icoSizes)
	mustWriteFile(filepath.Join("assets", "icon", "PvfForge.ico"), icoData)
	fmt.Printf("generated assets/icon/PvfForge.ico (%d bytes, %d sizes)\n", len(icoData), len(icoEntries))

	// 6. Generate Windows COFF resource .syso files for amd64 and arm64.
	const (
		machineAMD64 = 0x8664
		machineARM64 = 0xAA64
	)
	sysoAMD64 := buildIconSYSO(machineAMD64, icoEntries)
	sysoARM64 := buildIconSYSO(machineARM64, icoEntries)
	mustWriteFile(filepath.Join("cmd", "pvfforge", "rsrc_windows_amd64.syso"), sysoAMD64)
	mustWriteFile(filepath.Join("cmd", "pvfforge", "rsrc_windows_arm64.syso"), sysoARM64)
	fmt.Printf("generated cmd/pvfforge/rsrc_windows_amd64.syso (%d bytes)\n", len(sysoAMD64))
	fmt.Printf("generated cmd/pvfforge/rsrc_windows_arm64.syso (%d bytes)\n", len(sysoARM64))
}

func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

func resizeCatmull(src image.Image, size int) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	return dst
}

// squircleSDF returns signed distance (negative inside, positive outside) to an
// Apple-style continuous-curvature rounded square (flat sides + superellipse corners)
// centered at (0,0) with half-size half.
func squircleSDF(x, y, half, _ float64) float64 {
	// Corner blend zone ≈ 27.5% of full width (~226px on an 824px macOS icon body),
	// with superellipse corner exponent p=2.65 matching Apple's continuous corner curve.
	r := half * 0.55
	inner := half - r
	ax := math.Abs(x)
	ay := math.Abs(y)
	qx := ax - inner
	qy := ay - inner
	if qx <= 0 || qy <= 0 {
		return math.Max(ax, ay) - half
	}
	const p = 2.65
	d := math.Pow(math.Pow(qx/r, p)+math.Pow(qy/r, p), 1.0/p) * r
	return d - r
}

// renderMacOSIcon produces a 1024x1024 PNG following Apple macOS HIG:
// 824x824 continuous squircle centered at (512, 512), subtle drop shadow, and subtle top/edge specular rim.
func renderMacOSIcon(src image.Image, canvas int) *image.NRGBA {
	body := int(math.Round(float64(canvas) * (824.0 / 1024.0)))
	// Slight zoom (1.03x) into the source so the artwork fills the squircle cleanly.
	scaled := resizeCatmull(src, int(math.Round(float64(body)*1.04)))
	out := image.NewNRGBA(image.Rect(0, 0, canvas, canvas))

	cx := float64(canvas) / 2.0
	cy := float64(canvas) / 2.0
	half := float64(body) / 2.0
	const exp = 4.8

	// Drop shadow parameters (subtle downward offset).
	shOffY := float64(canvas) * (14.0 / 1024.0)
	shBlur := float64(canvas) * (28.0 / 1024.0)
	shMaxAlpha := 0.42

	sb := scaled.Bounds()
	scx := float64(sb.Dx()) / 2.0
	scy := float64(sb.Dy()) / 2.0

	for py := 0; py < canvas; py++ {
		for px := 0; px < canvas; px++ {
			fx := float64(px) + 0.5 - cx
			fy := float64(py) + 0.5 - cy
			d := squircleSDF(fx, fy, half, exp)

			// Anti-aliased body coverage.
			cov := clamp01(0.5 - d)

			// Soft drop shadow outside/behind the squircle.
			sd := squircleSDF(fx, fy-shOffY, half*0.992, exp)
			var shA float64
			if sd > -shBlur && sd < shBlur*2.2 {
				t := (sd + shBlur*0.35) / (shBlur * 1.45)
				if t < 0 {
					shA = shMaxAlpha
				} else if t < 1 {
					// Smooth cubic falloff
					u := 1 - t
					shA = shMaxAlpha * u * u * (3 - 2*u)
				}
			}

			if cov <= 0 {
				if shA > 0 {
					out.SetNRGBA(px, py, color.NRGBA{0, 0, 0, uint8(math.Round(shA * 255))})
				}
				continue
			}

			// Sample scaled artwork.
			sx := int(math.Round(scx + fx - 0.5))
			sy := int(math.Round(scy + fy - 0.5))
			sx = clampInt(sx, 0, sb.Dx()-1)
			sy = clampInt(sy, 0, sb.Dy()-1)
			c := scaled.NRGBAAt(sx, sy)

			r, g, b := float64(c.R), float64(c.G), float64(c.B)

			// Subtle inner metallic rim highlight (stronger at top, subtle warm gold tint at bottom/sides)
			// so the dark icon stays crisp on dark wallpapers & Dock.
			rimWidth := float64(canvas) * (3.2 / 1024.0)
			if d < 0 && d > -rimWidth*2.5 {
				rimT := 1.0 - math.Min(1.0, (-d)/rimWidth)
				if rimT > 0 {
					// Top edge gets cool bright specular, sides/bottom get subtle satin sheen.
					topWeight := clamp01((-fy/half + 0.35) * 0.8)
					rimStrength := (0.14 + 0.16*topWeight) * rimT
					r = lerp(r, 235, rimStrength)
					g = lerp(g, 215, rimStrength)
					b = lerp(b, 185, rimStrength)
				}
			}

			// Composite body over shadow on anti-aliased edge.
			if cov < 1 && shA > 0 {
				outA := cov + shA*(1-cov)
				if outA > 0 {
					r = (r * cov) / outA
					g = (g * cov) / outA
					b = (b * cov) / outA
				}
				out.SetNRGBA(px, py, color.NRGBA{
					uint8(clamp01(r/255) * 255),
					uint8(clamp01(g/255) * 255),
					uint8(clamp01(b/255) * 255),
					uint8(math.Round(clamp01(outA) * 255)),
				})
			} else {
				out.SetNRGBA(px, py, color.NRGBA{
					uint8(clamp01(r/255) * 255),
					uint8(clamp01(g/255) * 255),
					uint8(clamp01(b/255) * 255),
					uint8(math.Round(cov * 255)),
				})
			}
		}
	}
	return out
}

// renderCompactIcon produces a 1024x1024 PNG with minimal padding (968x968 squircle)
// ideal for Windows .ico / taskbar and in-app UI badges.
func renderCompactIcon(src image.Image, canvas int) *image.NRGBA {
	body := int(math.Round(float64(canvas) * 0.945))
	// Zoom slightly (1.10x) so the forge cube fills Windows taskbar/16px/32px icons boldly.
	scaled := resizeCatmull(src, int(math.Round(float64(body)*1.10)))
	out := image.NewNRGBA(image.Rect(0, 0, canvas, canvas))

	cx := float64(canvas) / 2.0
	cy := float64(canvas) / 2.0
	half := float64(body) / 2.0
	const exp = 4.8

	sb := scaled.Bounds()
	scx := float64(sb.Dx()) / 2.0
	scy := float64(sb.Dy()) / 2.0

	for py := 0; py < canvas; py++ {
		for px := 0; px < canvas; px++ {
			fx := float64(px) + 0.5 - cx
			fy := float64(py) + 0.5 - cy
			d := squircleSDF(fx, fy, half, exp)
			cov := clamp01(0.5 - d)
			if cov <= 0 {
				continue
			}

			sx := clampInt(int(math.Round(scx+fx-0.5)), 0, sb.Dx()-1)
			sy := clampInt(int(math.Round(scy+fy-0.5)), 0, sb.Dy()-1)
			c := scaled.NRGBAAt(sx, sy)
			r, g, b := float64(c.R), float64(c.G), float64(c.B)

			rimWidth := float64(canvas) * (4.0 / 1024.0)
			if d < 0 && d > -rimWidth*2.0 {
				rimT := 1.0 - math.Min(1.0, (-d)/rimWidth)
				if rimT > 0 {
					topWeight := clamp01((-fy/half + 0.35) * 0.8)
					rimStrength := (0.16 + 0.16*topWeight) * rimT
					r = lerp(r, 238, rimStrength)
					g = lerp(g, 212, rimStrength)
					b = lerp(b, 175, rimStrength)
				}
			}

			out.SetNRGBA(px, py, color.NRGBA{
				uint8(clamp01(r/255) * 255),
				uint8(clamp01(g/255) * 255),
				uint8(clamp01(b/255) * 255),
				uint8(math.Round(cov * 255)),
			})
		}
	}
	return out
}

func buildICNS(img1024 *image.NRGBA, outPath string) error {
	tmpDir, err := os.MkdirTemp("", "pvfforge-icns-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	iconsetDir := filepath.Join(tmpDir, "AppIcon.iconset")
	if err := os.MkdirAll(iconsetDir, 0o755); err != nil {
		return err
	}
	specs := []struct {
		name string
		size int
	}{
		{"icon_16x16.png", 16},
		{"icon_16x16@2x.png", 32},
		{"icon_32x32.png", 32},
		{"icon_32x32@2x.png", 64},
		{"icon_128x128.png", 128},
		{"icon_128x128@2x.png", 256},
		{"icon_256x256.png", 256},
		{"icon_256x256@2x.png", 512},
		{"icon_512x512.png", 512},
		{"icon_512x512@2x.png", 1024},
	}
	for _, sp := range specs {
		var img *image.NRGBA
		if sp.size == 1024 {
			img = img1024
		} else {
			img = resizeCatmull(img1024, sp.size)
		}
		if err := savePNG(filepath.Join(iconsetDir, sp.name), img); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	cmd := exec.Command("iconutil", "-c", "icns", iconsetDir, "-o", outPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("iconutil failed: %w: %s", err, string(out))
	}
	return nil
}

type icoEntry struct {
	size int
	png  []byte
}

func buildICO(img1024 *image.NRGBA, sizes []int) ([]byte, []icoEntry) {
	entries := make([]icoEntry, 0, len(sizes))
	for _, sz := range sizes {
		im := resizeCatmull(img1024, sz)
		var buf bytes.Buffer
		enc := png.Encoder{CompressionLevel: png.BestCompression}
		if err := enc.Encode(&buf, im); err != nil {
			fatalf("encode png %d: %v", sz, err)
		}
		entries = append(entries, icoEntry{size: sz, png: buf.Bytes()})
	}

	var out bytes.Buffer
	// ICONDIR: Reserved(2)=0, Type(2)=1 (icon), Count(2)
	binary.Write(&out, binary.LittleEndian, uint16(0))
	binary.Write(&out, binary.LittleEndian, uint16(1))
	binary.Write(&out, binary.LittleEndian, uint16(len(entries)))

	offset := uint32(6 + 16*len(entries))
	for _, e := range entries {
		w := uint8(e.size)
		h := uint8(e.size)
		if e.size >= 256 {
			w, h = 0, 0
		}
		out.WriteByte(w)                                       // bWidth
		out.WriteByte(h)                                       // bHeight
		out.WriteByte(0)                                       // bColorCount
		out.WriteByte(0)                                       // bReserved
		binary.Write(&out, binary.LittleEndian, uint16(1))     // wPlanes
		binary.Write(&out, binary.LittleEndian, uint16(32))    // wBitCount
		binary.Write(&out, binary.LittleEndian, uint32(len(e.png))) // dwBytesInRes
		binary.Write(&out, binary.LittleEndian, offset)        // dwImageOffset
		offset += uint32(len(e.png))
	}
	for _, e := range entries {
		out.Write(e.png)
	}
	return out.Bytes(), entries
}

// buildIconSYSO creates a minimal valid Windows COFF object (.syso) containing a .rsrc section
// with RT_ICON (3) entries (IDs 1..N) and RT_GROUP_ICON (14) entry (ID 1).
// Works with Go's linker for both GOARCH=amd64 (0x8664) and GOARCH=arm64 (0xAA64).
func buildIconSYSO(machine uint16, entries []icoEntry) []byte {
	const (
		rtIcon      = 3
		rtGroupIcon = 14
		langNeutral = 0x0409 // en-US
	)

	// Build RT_GROUP_ICON payload (GRPICONDIR + GRPICONDIRENTRY[N]).
	var grp bytes.Buffer
	binary.Write(&grp, binary.LittleEndian, uint16(0)) // idReserved
	binary.Write(&grp, binary.LittleEndian, uint16(1)) // idType = icon
	binary.Write(&grp, binary.LittleEndian, uint16(len(entries)))
	for i, e := range entries {
		w, h := uint8(e.size), uint8(e.size)
		if e.size >= 256 {
			w, h = 0, 0
		}
		grp.WriteByte(w)
		grp.WriteByte(h)
		grp.WriteByte(0)                                       // bColorCount
		grp.WriteByte(0)                                       // bReserved
		binary.Write(&grp, binary.LittleEndian, uint16(1))     // wPlanes
		binary.Write(&grp, binary.LittleEndian, uint16(32))    // wBitCount
		binary.Write(&grp, binary.LittleEndian, uint32(len(e.png))) // dwBytesInRes
		binary.Write(&grp, binary.LittleEndian, uint16(i+1))   // nID -> RT_ICON ID
	}
	grpBytes := grp.Bytes()

	// Layout of .rsrc section:
	// Level 1 (Root): 2 entries -> RT_ICON (3), RT_GROUP_ICON (14)
	// Level 2 (RT_ICON): len(entries) entries -> IDs 1..N
	// Level 2 (RT_GROUP_ICON): 1 entry -> ID 1
	// Level 3 (Language dirs): N for RT_ICON + 1 for RT_GROUP_ICON (each has 1 entry: langNeutral)
	// Data entry descriptors (IMAGE_RESOURCE_DATA_ENTRY, 16 bytes each): N + 1
	// Raw resource payloads (4-byte aligned)

	nIcons := len(entries)
	dirSize := func(n int) uint32 { return uint32(16 + 8*n) }

	offRoot := uint32(0)
	offTypeIcon := offRoot + dirSize(2)
	offTypeGroup := offTypeIcon + dirSize(nIcons)

	offLangIcon := make([]uint32, nIcons)
	cur := offTypeGroup + dirSize(1)
	for i := 0; i < nIcons; i++ {
		offLangIcon[i] = cur
		cur += dirSize(1)
	}
	offLangGroup := cur
	cur += dirSize(1)

	offDataEntryIcon := make([]uint32, nIcons)
	for i := 0; i < nIcons; i++ {
		offDataEntryIcon[i] = cur
		cur += 16
	}
	offDataEntryGroup := cur
	cur += 16

	align4 := func(v uint32) uint32 { return (v + 3) &^ 3 }
	cur = align4(cur)

	offPayloadIcon := make([]uint32, nIcons)
	for i, e := range entries {
		offPayloadIcon[i] = cur
		cur = align4(cur + uint32(len(e.png)))
	}
	offPayloadGroup := cur
	cur = align4(cur + uint32(len(grpBytes)))
	rsrcSize := cur

	rsrc := make([]byte, rsrcSize)
	putU16 := func(off uint32, v uint16) { binary.LittleEndian.PutUint16(rsrc[off:], v) }
	putU32 := func(off uint32, v uint32) { binary.LittleEndian.PutUint32(rsrc[off:], v) }
	const dirBit = uint32(0x80000000)

	writeDirHeader := func(off uint32, nIDs uint16) {
		// Characteristics(4), TimeDateStamp(4), Major(2), Minor(2), NumberOfNamedEntries(2), NumberOfIdEntries(2)
		putU16(off+14, nIDs)
	}
	writeDirEntry := func(off uint32, id, target uint32) {
		putU32(off, id)
		putU32(off+4, target)
	}

	// Root directory
	writeDirHeader(offRoot, 2)
	writeDirEntry(offRoot+16, rtIcon, dirBit|offTypeIcon)
	writeDirEntry(offRoot+24, rtGroupIcon, dirBit|offTypeGroup)

	// RT_ICON name/id directory
	writeDirHeader(offTypeIcon, uint16(nIcons))
	for i := 0; i < nIcons; i++ {
		writeDirEntry(offTypeIcon+16+uint32(i*8), uint32(i+1), dirBit|offLangIcon[i])
	}

	// RT_GROUP_ICON name/id directory
	writeDirHeader(offTypeGroup, 1)
	writeDirEntry(offTypeGroup+16, 1, dirBit|offLangGroup)

	// Language directories
	for i := 0; i < nIcons; i++ {
		writeDirHeader(offLangIcon[i], 1)
		writeDirEntry(offLangIcon[i]+16, langNeutral, offDataEntryIcon[i])
	}
	writeDirHeader(offLangGroup, 1)
	writeDirEntry(offLangGroup+16, langNeutral, offDataEntryGroup)

	// Data entries (OffsetToData gets relocated via IMAGE_REL_*_ADDR32NB)
	var relocOffsets []uint32
	for i, e := range entries {
		putU32(offDataEntryIcon[i], offPayloadIcon[i])
		putU32(offDataEntryIcon[i]+4, uint32(len(e.png)))
		relocOffsets = append(relocOffsets, offDataEntryIcon[i])
		copy(rsrc[offPayloadIcon[i]:], e.png)
	}
	putU32(offDataEntryGroup, offPayloadGroup)
	putU32(offDataEntryGroup+4, uint32(len(grpBytes)))
	relocOffsets = append(relocOffsets, offDataEntryGroup)
	copy(rsrc[offPayloadGroup:], grpBytes)

	// Relocation type for ADDR32NB (RVA):
	// AMD64: IMAGE_REL_AMD64_ADDR32NB = 0x0003
	// ARM64: IMAGE_REL_ARM64_ADDR32NB = 0x0002
	var relType uint16
	switch machine {
	case 0x8664:
		relType = 0x0003
	case 0xAA64:
		relType = 0x0002
	default:
		fatalf("unsupported machine: 0x%x", machine)
	}

	// Build COFF file:
	// - COFF File Header: 20 bytes
	// - 1 Section Header (.rsrc): 40 bytes
	// - Section Raw Data: rsrcSize bytes
	// - Relocations: 10 * len(relocOffsets) bytes
	// - Symbol Table: 1 symbol (.rsrc section symbol) = 18 bytes
	// - String Table: 4 bytes (size=4, empty)
	rawDataPtr := uint32(20 + 40)
	relocPtr := rawDataPtr + rsrcSize
	symTablePtr := relocPtr + uint32(10*len(relocOffsets))

	var obj bytes.Buffer
	// COFF Header
	binary.Write(&obj, binary.LittleEndian, machine)                // Machine
	binary.Write(&obj, binary.LittleEndian, uint16(1))              // NumberOfSections
	binary.Write(&obj, binary.LittleEndian, uint32(0))              // TimeDateStamp
	binary.Write(&obj, binary.LittleEndian, symTablePtr)            // PointerToSymbolTable
	binary.Write(&obj, binary.LittleEndian, uint32(1))              // NumberOfSymbols
	binary.Write(&obj, binary.LittleEndian, uint16(0))              // SizeOfOptionalHeader
	binary.Write(&obj, binary.LittleEndian, uint16(0x0104))         // Characteristics (32BIT_MACHINE | LINE_NUMS_STRIPPED; standard for COFF obj)

	// Section Header: ".rsrc\x00\x00\x00"
	obj.Write([]byte{'.', 'r', 's', 'r', 'c', 0, 0, 0})
	binary.Write(&obj, binary.LittleEndian, uint32(0))              // VirtualSize
	binary.Write(&obj, binary.LittleEndian, uint32(0))              // VirtualAddress
	binary.Write(&obj, binary.LittleEndian, rsrcSize)               // SizeOfRawData
	binary.Write(&obj, binary.LittleEndian, rawDataPtr)             // PointerToRawData
	binary.Write(&obj, binary.LittleEndian, relocPtr)               // PointerToRelocations
	binary.Write(&obj, binary.LittleEndian, uint32(0))              // PointerToLinenumbers
	binary.Write(&obj, binary.LittleEndian, uint16(len(relocOffsets))) // NumberOfRelocations
	binary.Write(&obj, binary.LittleEndian, uint16(0))              // NumberOfLinenumbers
	// IMAGE_SCN_CNT_INITIALIZED_DATA (0x40) | IMAGE_SCN_MEM_READ (0x40000000) | IMAGE_SCN_ALIGN_4BYTES (0x00300000)
	binary.Write(&obj, binary.LittleEndian, uint32(0x40300040))

	// Section Raw Data
	obj.Write(rsrc)

	// Relocations (all target symbol index 0: .rsrc)
	for _, roff := range relocOffsets {
		binary.Write(&obj, binary.LittleEndian, roff)    // VirtualAddress (offset within .rsrc)
		binary.Write(&obj, binary.LittleEndian, uint32(0)) // SymbolTableIndex (.rsrc)
		binary.Write(&obj, binary.LittleEndian, relType) // Type (ADDR32NB)
	}

	// Symbol Table: symbol 0 = ".rsrc"
	obj.Write([]byte{'.', 'r', 's', 'r', 'c', 0, 0, 0})
	binary.Write(&obj, binary.LittleEndian, uint32(0)) // Value
	binary.Write(&obj, binary.LittleEndian, int16(1))  // SectionNumber (1-based)
	binary.Write(&obj, binary.LittleEndian, uint16(0)) // Type
	obj.WriteByte(3)                                   // StorageClass = IMAGE_SYM_CLASS_STATIC
	obj.WriteByte(0)                                   // NumberOfAuxSymbols

	// String Table (length = 4, no long strings)
	binary.Write(&obj, binary.LittleEndian, uint32(4))

	return obj.Bytes()
}

func savePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(f, img)
}

func mustSavePNG(path string, img image.Image) {
	if err := savePNG(path, img); err != nil {
		fatalf("save %s: %v", path, err)
	}
}

func mustWriteFile(path string, data []byte) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		fatalf("write %s: %v", path, err)
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
