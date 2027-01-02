package ber

import (
	"math"
	"testing"
)

var negativeZero = math.Copysign(0, -1)

func TestRealEncoding(t *testing.T) {
	for _, value := range []float64{
		0.15625,
		-0.15625,
		math.Inf(1),
		math.Inf(-1),
		math.NaN(),
		negativeZero,
		0.0,
	} {
		enc := encodeFloat(value)
		dec, err := ParseReal(enc)
		if err != nil {
			t.Errorf("Failed to decode %f (%v): %s", value, enc, err)
		}
		if dec != value {
			if !(math.IsNaN(dec) && math.IsNaN(value)) {
				t.Errorf("decoded value != orig: %f <=> %f", value, dec)
			}
		}
	}
}

func TestRealBinaryDecodingTC10(t *testing.T) {
	// This is the content of tests/tc10.ber. The orignal test suite would emit a
	// "Needlessly long format" warning which we don't care about.
	dec, err := DecodePacketErr([]byte{0x09, 0x07, 0x83, 0x04, 0xff, 0xff, 0xff, 0xfb, 0x05})
	expected := 0.156250
	if err != nil {
		t.Errorf("Failed to decode: %s", err)
	}
	result := dec.Value.(float64)
	if result != expected {
		t.Errorf("invalid value parsed in tc10: %f <=> %f", result, expected)
	}
}

func TestRealBinaryUnsignedMantissa(t *testing.T) {
	for _, tc := range []struct {
		content  []byte
		expected float64
	}{
		{[]byte{0x80, 0x00, 0x7f}, 127},
		{[]byte{0x80, 0x00, 0x81}, 129},
		{[]byte{0xc0, 0x00, 0x81}, -129},
		{[]byte{0x80, 0x00, 0x00, 0x81}, 129},
		{[]byte{0x80, 0xff, 0xc9}, 100.5},
		{[]byte{0x8c, 0x00, 0xff}, 2040},
		{[]byte{0x80, 0x00, 0x80, 0, 0, 0, 0, 0, 0, 0}, 1 << 63},
	} {
		dec, err := ParseReal(tc.content)
		if err != nil {
			t.Errorf("Failed to decode % x: %s", tc.content, err)
		}
		if dec != tc.expected {
			t.Errorf("decoded % x: got %f, expected %f", tc.content, dec, tc.expected)
		}
	}

	for _, content := range [][]byte{{0x80, 0x00, 0x00}, {0xc0, 0x00, 0x00}} {
		if dec, err := ParseReal(content); err == nil {
			t.Errorf("decoded zero mantissa % x without an error: %f", content, dec)
		}
	}
}
