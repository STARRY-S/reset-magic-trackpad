package util

import "testing"

func TestParseUint16(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    uint16
		wantErr bool
	}{
		{name: "hex with prefix", input: "0x0324", want: 0x0324},
		{name: "decimal", input: "804", want: 804},
		{name: "trimmed hex", input: "  0x0265  ", want: 0x0265},
		{name: "empty", input: "", wantErr: true},
		{name: "overflow", input: "0x10000", wantErr: true},
		{name: "invalid", input: "not-a-number", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseUint16(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseUint16(%q) expected error, got %d", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseUint16(%q) unexpected error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("ParseUint16(%q) = %#x, want %#x", tc.input, got, tc.want)
			}
		})
	}
}

func TestIsTrackpadName(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "Magic Trackpad", want: true},
		{name: "Alice's trackpad", want: true},
		{name: "Tom's trackpad", want: true},
		{name: "妙控板", want: true},
		{name: "巧控板", want: true},
		{name: "精妙觸控板", want: true},
		{name: "Magic トラックパッド", want: true},
		{name: "매직 트랙패드", want: true},
		{name: "Трекпад", want: true},
		{name: "Pavé tactile", want: true},
		{name: "Panel táctil", want: true},
		{name: "AirPods Pro", want: false},
		{name: "Magic Keyboard", want: false},
	}

	for _, tc := range tests {
		if got := IsTrackpadName(tc.name); got != tc.want {
			t.Errorf("IsTrackpadName(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}
