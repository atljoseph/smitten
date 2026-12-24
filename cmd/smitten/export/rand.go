package export

import (
	"crypto/rand"
	"encoding/binary"
)

func randSuffix() uint32 {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return binary.BigEndian.Uint32(b[:]) & 0x7fffffff
}
