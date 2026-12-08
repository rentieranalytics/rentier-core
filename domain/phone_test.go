package domain

import (
	"errors"
	"testing"
)

// CVE-2026-81193 / GHSA-374v-j3m9-frpm: phonenumbers.Parse <= v1.8.0 panicked
// ("slice bounds out of range") on RFC3966 input with "tel:" after
// ";phone-context=". NewPhone must return ErrInvalidPhoneNumber instead.
func TestNewPhoneRejectsTelAfterPhoneContext(t *testing.T) {
	inputs := []string{
		"5;phone-context=+1;tel:x",
		"5;phone-context=+49;foo=tel:",
		"5;phone-context=+48;tel:502973866",
	}
	for _, in := range inputs {
		t.Run(in, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("NewPhone(%q) panicked: %v", in, r)
				}
			}()
			_, err := NewPhone(in)
			if !errors.Is(err, ErrInvalidPhoneNumber) {
				t.Fatalf("NewPhone(%q) err = %v, want ErrInvalidPhoneNumber", in, err)
			}
		})
	}
}
