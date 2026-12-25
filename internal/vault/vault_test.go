package vault

import (
	"crypto/rand"
	"errors"
	"github.com/google/uuid"
	"os"
	"testing"
)

func TestSystem(t *testing.T) {
	if os.Getenv("DBBRIDGE_TEST_VAULT") != "1" {
		t.Skip("requires a disposable OS keychain entry")
	}
	v := System{}
	id := uuid.NewString()
	pw := "测 试\n" + rand.Text() + " "
	if err := v.Set(id, pw); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := v.Delete(id); err != nil {
			t.Error("keychain cleanup", id, err)
		}
	})
	for i := 0; i < 2; i++ {
		got, err := v.Get(id)
		if err != nil || got != pw {
			t.Fatal("keychain read failed", err)
		}
		pw = rand.Text()
		if err := v.Set(id, pw); err != nil {
			t.Fatal(err)
		}
	}
	if err := v.Delete(id); err != nil {
		t.Fatal(err)
	}
	if _, err := v.Get(id); !errors.Is(err, ErrMissing) {
		t.Fatal("keychain item was not removed")
	}
}
