//go:build cgo

package vault

import "testing"

// Exercise Apple's numeric status values without opening the user's keychain.
func TestKeychainStatus(t *testing.T) {
	for _, tc := range []struct {
		name string
		got  error
		want error
	}{
		{"success", keychainError(0), nil},
		{"missing item", keychainError(-25300), ErrMissing},
		{"interaction not allowed", keychainError(-25308), errInteraction},
		{"authentication failed", keychainError(-25293), errAuth},
		{"user canceled", keychainError(-128), errCanceled},
		{"not available", keychainError(-25291), errUnavailable},
		{"missing entitlement", keychainError(-34018), errEntitlement},
		{"bad object format", keychainError(-67049), errIdentity},
		{"code requirement failed", keychainError(-67050), errIdentity},
		{"code changed", keychainError(-67034), errIdentity},
		{"signature failed", keychainError(-67061), errIdentity},
		{"unknown status", keychainError(-123456), errKeychain},
		{"deleted", keychainDeleteError(0), nil},
		{"already deleted", keychainDeleteError(-25300), nil},
		{"delete denied", keychainDeleteError(-25293), errAuth},
	} {
		if tc.got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}
