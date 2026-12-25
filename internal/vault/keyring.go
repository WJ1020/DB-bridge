//go:build !darwin

package vault

import (
	"errors"

	"github.com/zalando/go-keyring"
)

func (System) Get(id string) (string, error) {
	s, err := keyring.Get(service, id)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", ErrMissing
	}
	if err != nil {
		return "", ErrLocked
	}
	return s, nil
}
func (System) Set(id, value string) error {
	if err := keyring.Set(service, id, value); err != nil {
		return ErrLocked
	}
	return nil
}
func (System) Delete(id string) error {
	if err := keyring.Delete(service, id); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return ErrLocked
	}
	return nil
}
