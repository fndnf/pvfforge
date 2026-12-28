package npk

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
)

const (
	ddsMagic      = "DDS "
	ddsHeaderSize = 128

	fourCCDXT1 = "DXT1"
	fourCCDXT3 = "DXT3"
	fourCCDXT5 = "DXT5"
)

var errDDSTruncated = errors.New("npk: truncated DXT block data")

func DecodeDDS(data []byte) (*image.NRGBA, error) {
	if len(data) < ddsHeaderSize || string(data[:4]) != ddsMagic {
		return nil, errors.New("npk: not a DDS texture")
	}
	height := int(int32(binary.LittleEndian.Uint32(data[12:])))
	width := int(int32(binary.LittleEndian.Uint32(data[16:])))
	fourCC := string(data[84:88])

	start := ddsHeaderSize
	if s := int64(binary.LittleEndian.Uint32(data[4:])) + 4; s > ddsHeaderSize && s < int64(len(data)) {
		start = int(s)
	}
	return decodeDXT(data[start:], width, height, fourCC)
}

func decodeDXT(data []byte, width, height int, fourCC string) (*image.NRGBA, error) {
	if err := checkDimensions(width, height); err != nil {
		return nil, err
	}
	blockSize := 16
	switch fourCC {
	case fourCCDXT1:
		blockSize = 8
	case fourCCDXT3, fourCCDXT5:
	default:
		return nil, fmt.Errorf("npk: unsupported DDS pixel format %q", fourCC)
	}
	cols, rows := (width+3)/4, (height+3)/4
	if len(data) < cols*rows*blockSize {
		return nil, errDDSTruncated
	}

	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	var block [16][4]byte
	for by := range rows {
		for bx := range cols {
			src := data[(by*cols+bx)*blockSize:][:blockSize]
			switch fourCC {
			case fourCCDXT1:
				decodeColorBlock(src, &block, true)
			case fourCCDXT3:
				decodeColorBlock(src[8:], &block, false)
				alpha := binary.LittleEndian.Uint64(src)
				for i := range block {
					block[i][3] = byte(alpha&0xF) * 17
					alpha >>= 4
				}
			case fourCCDXT5:
				decodeColorBlock(src[8:], &block, false)
				decodeAlphaBlock(src, &block)
			}
			for y := range min(4, height-by*4) {
				row := img.Pix[(by*4+y)*img.Stride+bx*16:]
				for x := range min(4, width-bx*4) {
					copy(row[x*4:x*4+4], block[y*4+x][:])
				}
			}
		}
	}
	return img, nil
}

// The BC1 three-color mode with a transparent fourth entry only exists for DXT1.
func decodeColorBlock(src []byte, out *[16][4]byte, dxt1 bool) {
	c0, c1 := binary.LittleEndian.Uint16(src), binary.LittleEndian.Uint16(src[2:])
	palette := [4][4]byte{rgb565(c0), rgb565(c1)}
	a, b := palette[0], palette[1]
	if !dxt1 || c0 > c1 {
		for i := range 3 {
			palette[2][i] = byte((2*int(a[i]) + int(b[i])) / 3)
			palette[3][i] = byte((int(a[i]) + 2*int(b[i])) / 3)
		}
		palette[2][3], palette[3][3] = 0xFF, 0xFF
	} else {
		for i := range 3 {
			palette[2][i] = byte((int(a[i]) + int(b[i])) / 2)
		}
		palette[2][3] = 0xFF
	}
	bits := binary.LittleEndian.Uint32(src[4:])
	for i := range out {
		out[i] = palette[bits&3]
		bits >>= 2
	}
}

func decodeAlphaBlock(src []byte, out *[16][4]byte) {
	a0, a1 := int(src[0]), int(src[1])
	alpha := [8]byte{src[0], src[1]}
	if a0 > a1 {
		for i := 1; i <= 6; i++ {
			alpha[i+1] = byte(((7-i)*a0 + i*a1) / 7)
		}
	} else {
		for i := 1; i <= 4; i++ {
			alpha[i+1] = byte(((5-i)*a0 + i*a1) / 5)
		}
		alpha[6], alpha[7] = 0, 0xFF
	}
	bits := binary.LittleEndian.Uint64(src) >> 16
	for i := range out {
		out[i][3] = alpha[bits&7]
		bits >>= 3
	}
}

func rgb565(c uint16) [4]byte {
	r, g, b := byte(c>>11), byte(c>>5&0x3F), byte(c&0x1F)
	return [4]byte{r<<3 | r>>2, g<<2 | g>>4, b<<3 | b>>2, 0xFF}
}
