package toml

import (
	"testing"
	"time"
)

func TestEncodeTimeOutOfRange(t *testing.T) {
	tests := []struct {
		name  string
		value time.Time
	}{
		{
			name:  "year above 9999",
			value: time.Date(10000, 1, 2, 3, 4, 5, 0, time.UTC),
		},
		{
			name:  "negative year",
			value: time.Date(-1, 1, 2, 3, 4, 5, 0, time.UTC),
		},
		{
			name:  "zone offset with seconds",
			value: time.Date(2024, 1, 2, 3, 4, 5, 0, time.FixedZone("", 30)),
		},
		{
			name:  "zone offset beyond 24 hours",
			value: time.Date(2024, 1, 2, 3, 4, 5, 0, time.FixedZone("", 24*60*60)),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			inputs := []any{
				struct {
					T time.Time `toml:"t"`
				}{test.value},
				struct {
					T []time.Time `toml:"t"`
				}{[]time.Time{test.value}},
			}
			for _, input := range inputs {
				if _, err := Marshal(input); err == nil {
					t.Errorf("Marshal(%T) returned nil error for an unrepresentable time", input)
				}
			}
		})
	}
}

func TestEncodeTimeRepresentable(t *testing.T) {
	tests := []struct {
		name  string
		value time.Time
	}{
		{
			name:  "year zero",
			value: time.Date(0, 1, 2, 3, 4, 5, 0, time.UTC),
		},
		{
			name:  "year 9999",
			value: time.Date(9999, 1, 2, 3, 4, 5, 0, time.UTC),
		},
		{
			name:  "positive zone boundary",
			value: time.Date(2024, 1, 2, 3, 4, 5, 0, time.FixedZone("", 24*60*60-60)),
		},
		{
			name:  "negative zone boundary",
			value: time.Date(2024, 1, 2, 3, 4, 5, 0, time.FixedZone("", -(24*60*60-60))),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := struct {
				T time.Time `toml:"t"`
			}{test.value}
			encoded, err := Marshal(input)
			if err != nil {
				t.Fatalf("Marshal returned an error for a representable time: %v", err)
			}

			var decoded struct {
				T time.Time `toml:"t"`
			}
			if err := Unmarshal(encoded, &decoded); err != nil {
				t.Fatalf("Unmarshal returned an error for %q: %v", encoded, err)
			}
			if !decoded.T.Equal(test.value) {
				t.Errorf("round trip changed the time from %v to %v", test.value, decoded.T)
			}
		})
	}
}
