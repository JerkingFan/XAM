package repository

import (
	"testing"
)

func TestErrNotFound(t *testing.T) {
	if ErrNotFound == nil {
		t.Fatal("ErrNotFound should not be nil")
	}
	if ErrNotFound.Error() != "user not found" {
		t.Errorf("ErrNotFound message: %q", ErrNotFound.Error())
	}
}
