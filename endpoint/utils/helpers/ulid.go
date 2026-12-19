package helpers

import (
	"crypto/rand"
	"encoding/binary"
	"time"
)

const crockfordBase32 = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// GenerateULID returns a 26-character Crockford Base32 ULID string.
func GenerateULID() (string, error) {
	var raw [16]byte
	ms := uint64(time.Now().UnixMilli())

	// 48-bit big-endian millisecond timestamp
	var ts [8]byte
	binary.BigEndian.PutUint64(ts[:], ms)
	copy(raw[0:6], ts[2:8])

	// 80-bit cryptographic randomness
	if _, err := rand.Read(raw[6:16]); err != nil {
		return "", err
	}

	var out [26]byte
	// Encode 10 timestamp characters (48 bits -> 2 padding bits + 48 = 50 bits)
	out[0] = crockfordBase32[(raw[0]&0xE0)>>5]
	out[1] = crockfordBase32[raw[0]&0x1F]
	out[2] = crockfordBase32[(raw[1]&0xF8)>>3]
	out[3] = crockfordBase32[((raw[1]&0x07)<<2)|((raw[2]&0xC0)>>6)]
	out[4] = crockfordBase32[(raw[2]&0x3E)>>1]
	out[5] = crockfordBase32[((raw[2]&0x01)<<4)|((raw[3]&0xF0)>>4)]
	out[6] = crockfordBase32[((raw[3]&0x0F)<<1)|((raw[4]&0x80)>>7)]
	out[7] = crockfordBase32[(raw[4]&0x7C)>>2]
	out[8] = crockfordBase32[((raw[4]&0x03)<<3)|((raw[5]&0xE0)>>5)]
	out[9] = crockfordBase32[raw[5]&0x1F]

	// Encode 16 randomness characters (80 bits = 16 * 5 bits)
	out[10] = crockfordBase32[(raw[6]&0xF8)>>3]
	out[11] = crockfordBase32[((raw[6]&0x07)<<2)|((raw[7]&0xC0)>>6)]
	out[12] = crockfordBase32[(raw[7]&0x3E)>>1]
	out[13] = crockfordBase32[((raw[7]&0x01)<<4)|((raw[8]&0xF0)>>4)]
	out[14] = crockfordBase32[((raw[8]&0x0F)<<1)|((raw[9]&0x80)>>7)]
	out[15] = crockfordBase32[(raw[9]&0x7C)>>2]
	out[16] = crockfordBase32[((raw[9]&0x03)<<3)|((raw[10]&0xE0)>>5)]
	out[17] = crockfordBase32[raw[10]&0x1F]
	out[18] = crockfordBase32[(raw[11]&0xF8)>>3]
	out[19] = crockfordBase32[((raw[11]&0x07)<<2)|((raw[12]&0xC0)>>6)]
	out[20] = crockfordBase32[(raw[12]&0x3E)>>1]
	out[21] = crockfordBase32[((raw[12]&0x01)<<4)|((raw[13]&0xF0)>>4)]
	out[22] = crockfordBase32[((raw[13]&0x0F)<<1)|((raw[14]&0x80)>>7)]
	out[23] = crockfordBase32[(raw[14]&0x7C)>>2]
	out[24] = crockfordBase32[((raw[14]&0x03)<<3)|((raw[15]&0xE0)>>5)]
	out[25] = crockfordBase32[raw[15]&0x1F]

	return string(out[:]), nil
}
