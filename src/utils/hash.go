package utils

import (
	"crypto/sha256"
	"encoding/binary"

)

/**
 * hash - returns the hash of the given key
 */
 func Hash(key string) uint64 {
	hash := sha256.New()
	hash.Write([]byte(key))
	hashBytes := hash.Sum(nil)
	return binary.BigEndian.Uint64(hashBytes[:8])
}