package khqr

import "testing"

// Test helpers shared by more than one test file.

const (
	testUniqueID = "0VZxQCKux7Kq2Z"
	// testQRBase is a static QR up to (not including) tag 99.
	testQRBase = "00020101021129180014jonhsmith@nbcq5204599953031165802KH5910Jonh Smith6010Phnom Penh"
)

// onlyTimestamps is a tag 99 value from before sub-tags 02 to 04 existed.
var onlyTimestamps = encodeTLV(subtagCreationTimestamp, "1793750000000") + encodeTLV(subtagExpirationTimestamp, "1793750600000")

// qrWithTag99 appends tag 99 (when not empty) and a valid CRC to testQRBase.
func qrWithTag99(tagValue string) string {
	payload := testQRBase
	if tagValue != "" {
		payload += encodeTLV(tagTimestamp, tagValue)
	}
	payload += tagCRC + "04"
	return payload + crc16Hex(payload)
}

// ptr returns a pointer to v.
func ptr[T any](v T) *T { return &v }

// assertPtr reports when got and want differ: one nil and the other not, or different values.
func assertPtr[T comparable](t *testing.T, name string, got, want *T) {
	t.Helper()
	switch {
	case got == nil && want == nil:
	case got == nil || want == nil:
		t.Errorf("%s = %v, want %v", name, got, want)
	case *got != *want:
		t.Errorf("%s = %v, want %v", name, *got, *want)
	}
}
