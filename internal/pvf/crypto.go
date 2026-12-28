package pvf

import (
	"encoding/binary"
	"math/bits"
)

const (
	BlockXorKey uint32 = 0x81A79011

	BlockRotateBits = 6
)

var (
	FooterSignature = []byte("\x00This pvf Pack was created by pvfUtility.")

	crcTable [256]uint32
)

func init() {

	var c uint32 = 1
	for step := uint32(128); step != 0; step >>= 1 {
		var poly uint32
		if c&1 != 0 {
			poly = 0xEDB88320
		}
		c = (c >> 1) ^ poly
		stride := step * 2
		for base, dst := uint32(0), step; base < 256; base, dst = base+stride, dst+stride {
			crcTable[dst] = crcTable[base] ^ c
		}
	}
}

func AlignedLen(n int) int {
	if n <= 0 {
		return 0
	}
	return (n + 3) &^ 3
}

func NameHash(nameBytes []byte) uint32 {
	var h uint32 = 5381
	for _, b := range nameBytes {
		h = h*33 + uint32(b)
	}
	return h * 33
}

func CreateBuffKey(data []byte, alignedLen int, seed uint32) uint32 {
	crc := ^seed
	for i := 0; i < alignedLen; i += 4 {
		crc = (crc >> 8) ^ crcTable[(uint32(data[i])^crc)&0xFF]
		crc = (crc >> 8) ^ crcTable[(uint32(data[i+1])^crc)&0xFF]
		crc = (crc >> 8) ^ crcTable[(uint32(data[i+2])^crc)&0xFF]
		crc = (crc >> 8) ^ crcTable[(uint32(data[i+3])^crc)&0xFF]
	}
	return ^crc
}

func DecryptBlock(src []byte, checksum uint32) []byte {
	n := len(src) &^ 3
	dst := make([]byte, n)
	key := BlockXorKey ^ checksum
	for i := 0; i < n; i += 4 {
		v := binary.LittleEndian.Uint32(src[i : i+4])
		plain := bits.RotateLeft32(v^key, -BlockRotateBits)
		binary.LittleEndian.PutUint32(dst[i:i+4], plain)
	}
	return dst
}

func EncryptBlock(src []byte, checksum uint32) []byte {
	aligned := AlignedLen(len(src))
	if aligned == 0 {
		return nil
	}
	padded := src
	if len(src) < aligned {
		padded = make([]byte, aligned)
		copy(padded, src)
	}
	dst := make([]byte, aligned)
	key := checksum ^ BlockXorKey
	for i := 0; i < aligned; i += 4 {
		v := binary.LittleEndian.Uint32(padded[i : i+4])
		cipher := bits.RotateLeft32(v, BlockRotateBits) ^ key
		binary.LittleEndian.PutUint32(dst[i:i+4], cipher)
	}
	return dst
}
