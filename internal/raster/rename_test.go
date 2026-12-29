package raster

import (
	"context"
	"errors"
	"os"
	"testing"
)

func TestRenameRetry(t *testing.T) {
	refused := &os.LinkError{Op: "rename", Old: "a", New: "b", Err: os.ErrPermission}
	other := errors.New("another failure")
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name  string
		ctx   context.Context
		fails int // how often the rename fails, with err
		err   error
		want  error
		calls int
	}{
		{"at once", context.Background(), 0, nil, nil, 1},
		{"refused two times", context.Background(), 2, refused, nil, 3},
		{"always refused", context.Background(), 100, refused, os.ErrPermission, 7},
		{"another error", context.Background(), 100, other, other, 1},
		{"cancelled", cancelled, 100, refused, context.Canceled, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			err := renameRetry(tt.ctx, "a", "b", func(from, to string) error {
				if from != "a" || to != "b" {
					t.Errorf("rename(%q, %q)", from, to)
				}
				calls++
				if calls > tt.fails {
					return nil
				}
				return tt.err
			})
			if !errors.Is(err, tt.want) || calls != tt.calls {
				t.Errorf("error = %v after %d calls, want %v after %d", err, calls, tt.want, tt.calls)
			}
		})
	}
}
