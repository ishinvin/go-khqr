package khqr

import "crypto/rand"

const (
	uniqueIDAlphabet        = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	uniqueIDBase            = len(uniqueIDAlphabet)
	uniqueIDTimestampLength = 8
	uniqueIDLength          = 14
	// uniqueIDByteLimit is 62 * 4; bytes at or above it are skipped to avoid modulo bias.
	uniqueIDByteLimit = 248
)

// generateUniqueID returns 8 base-62 timestamp characters followed by 6 random ones.
func generateUniqueID(timestamp int64) string {
	id := make([]byte, uniqueIDLength)
	for i := uniqueIDTimestampLength - 1; i >= 0; i-- {
		id[i] = uniqueIDAlphabet[timestamp%int64(uniqueIDBase)]
		timestamp /= int64(uniqueIDBase)
	}

	// rand.Read never returns an error since Go 1.24.
	buf := make([]byte, uniqueIDLength)
	for n := uniqueIDTimestampLength; n < uniqueIDLength; {
		_, _ = rand.Read(buf)
		for _, b := range buf {
			if b < uniqueIDByteLimit && n < uniqueIDLength {
				id[n] = uniqueIDAlphabet[int(b)%uniqueIDBase]
				n++
			}
		}
	}
	return string(id)
}
