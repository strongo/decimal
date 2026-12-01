//go:build go1.27

package decimal

import (
	"bytes"
	jsonv1 "encoding/json"
	jsonv2 "encoding/json/v2"
	"math"
	"testing"
)

func TestDecimal64p2JSONV2Compatibility(t *testing.T) {
	for _, value := range []Decimal64p2{0, 123, -123, math.MinInt64, math.MaxInt64} {
		legacy, err := jsonv1.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		data, err := jsonv2.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(data, legacy) {
			t.Fatalf("Marshal(%d) = %s, v1 = %s", value, data, legacy)
		}
		var decoded Decimal64p2
		if err := jsonv2.Unmarshal(data, &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded != value {
			t.Fatalf("round trip = %d, want %d", decoded, value)
		}
	}
	for _, input := range []string{"1.23", "-1.23", "0.01", "-0.01"} {
		var legacy, decoded Decimal64p2
		if err := jsonv1.Unmarshal([]byte(input), &legacy); err != nil {
			t.Fatal(err)
		}
		if err := jsonv2.Unmarshal([]byte(input), &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded != legacy {
			t.Fatalf("Unmarshal(%s) = %d, v1 = %d", input, decoded, legacy)
		}
	}
}
