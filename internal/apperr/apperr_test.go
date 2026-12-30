package apperr

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"
)

type sqliteError int

func (e sqliteError) Error() string { return fmt.Sprintf("sqlite result %d", int(e)) }
func (e sqliteError) Code() int     { return int(e) }

func TestFullDiskHasItsOwnCode(t *testing.T) {
	for name, err := range map[string]error{
		"file":   fmt.Errorf("save: %w", &os.PathError{Op: "write", Path: "article.md", Err: syscall.ENOSPC}),
		"sqlite": fmt.Errorf("commit: %w", sqliteError(13)),
	} {
		got := As(err)
		if got.Code != "disk_full" || !strings.Contains(got.Message, err.Error()) || Exit(got.Code) != 1 {
			t.Errorf("%s: got %+v, exit %d", name, got, Exit(got.Code))
		}
	}
	for _, err := range []error{sqliteError(5), &os.PathError{Op: "open", Path: "database or disk is full.md", Err: os.ErrPermission}} {
		if got := As(err); got.Code != "internal_error" {
			t.Errorf("%v became %s", err, got.Code)
		}
	}
}
