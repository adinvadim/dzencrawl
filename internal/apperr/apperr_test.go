package apperr

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"
)

func TestFullDiskHasItsOwnCode(t *testing.T) {
	for name, err := range map[string]error{
		"file":   fmt.Errorf("save: %w", &os.PathError{Op: "write", Path: "article.md", Err: syscall.ENOSPC}),
		"sqlite": errors.New("database or disk is full (13)"),
	} {
		got := As(err)
		if got.Code != "disk_full" || !strings.Contains(got.Message, err.Error()) || Exit(got.Code) != 1 {
			t.Errorf("%s: got %+v, exit %d", name, got, Exit(got.Code))
		}
	}
	if got := As(os.ErrPermission); got.Code != "internal_error" {
		t.Errorf("permission error became %s", got.Code)
	}
}
