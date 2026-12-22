package usb

import (
	"testing"

	"github.com/google/gousb"
)

func TestMatchDevice(t *testing.T) {
	tests := []struct {
		name    string
		vendor  gousb.ID
		product gousb.ID
		opts    Options
		want    bool
	}{
		{
			name:    "default matches USB-C trackpad",
			vendor:  AppleVendorID,
			product: 0x0324,
			want:    true,
		},
		{
			name:    "default matches Lightning trackpad",
			vendor:  AppleVendorID,
			product: 0x0265,
			want:    true,
		},
		{
			name:    "default ignores other Apple device",
			vendor:  AppleVendorID,
			product: 0x029c,
			want:    false,
		},
		{
			name:    "non-Apple vendor is rejected even with matching PID",
			vendor:  0x1234,
			product: 0x0324,
			want:    false,
		},
		{
			name:    "explicit PID override matches custom product",
			vendor:  AppleVendorID,
			product: 0x9999,
			opts:    Options{ProductID: 0x9999, HasProductID: true},
			want:    true,
		},
		{
			name:    "explicit PID override rejects other known trackpad",
			vendor:  AppleVendorID,
			product: 0x0324,
			opts:    Options{ProductID: 0x0265, HasProductID: true},
			want:    false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := MatchDevice(tc.vendor, tc.product, tc.opts); got != tc.want {
				t.Errorf("MatchDevice(%v, %v, %+v) = %v, want %v", tc.vendor, tc.product, tc.opts, got, tc.want)
			}
		})
	}
}
