package files

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_fileServer_Symlink_Legacy(t *testing.T) {
	tests := []struct {
		name       string
		oldpath    string
		newpath    string
		wantErr    error
		skipCreate bool
	}{
		{
			name:    "symlink out of root",
			oldpath: "testfile",
			newpath: "../escape",
			wantErr: ErrSymlinkNotSupported,
		},
		{
			name:    "symlink within allowed folders",
			oldpath: "internal/testfile",
			newpath: "../escape",
			wantErr: ErrSymlinkNotSupported,
		},
		{
			name:    "symlink to a root file resolves to localized",
			oldpath: "testfile",
			newpath: "/escape",
			wantErr: ErrSymlinkNotSupported,
		},
		{
			name:    "up directories for days",
			oldpath: "../../../../../../etc/passwd",
			newpath: "passwd",
			wantErr: ErrSymlinkNotSupported,
		},
	}

	p, err := os.MkdirTemp("", "*")
	if !assert.NoError(t, err) {
		return
	}
	defer os.RemoveAll(p)

	sfp, err := NewFileServer(p, 0, 0, true)
	if !assert.NoError(t, err) {
		return
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.skipCreate {
				parent := filepath.Dir(tt.oldpath)
				if parent != "" {
					os.MkdirAll(filepath.Join(p, parent), 0755)
				}
				defer func() {
					f, _ := os.ReadDir(p)
					for _, v := range f {
						z := filepath.Join(p, v.Name())
						os.RemoveAll(z)
					}
				}()
			}

			gotErr := sfp.Symlink(tt.oldpath, tt.newpath)
			if gotErr != tt.wantErr {
				t.Errorf("Symlink() failed: got: %v, wanted: %v", gotErr, tt.wantErr)
				return
			}

			if gotErr == nil {
				fmt.Printf("Confirming this did not bypass and write to %s\n", tt.newpath)
				if !assert.NoFileExists(t, tt.newpath) {
					return
				}

				writtenPath := filepath.Join(p, filepath.Dir("/"+tt.newpath), filepath.Base(tt.newpath))
				fmt.Printf("Opening %s\n", writtenPath)
				result, err := os.Readlink(writtenPath)
				if !assert.NoError(t, err) {
					return
				}
				if filepath.IsAbs(result) {
					if assert.Truef(t, strings.HasPrefix(result, p), "Expected prefix of %s but is missing: %s", p, result) {
						return
					}
				}
			}
		})
	}
}

func Test_prepPath(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "escape",
			source: "../..",
			want:   "",
		},
		{
			name:   "escape2",
			source: "/../..",
			want:   "",
		},
		{
			name:   "escape3",
			source: "../../etc/passwd",
			want:   "etc/passwd",
		},
		{
			name:   "empty",
			source: "",
			want:   "",
		},
		{
			name:   "root",
			source: "/",
			want:   "",
		},
		{
			name:   "good",
			source: "some/path",
			want:   "some/path",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, prepPath(tt.source), "prepPath(%v)", tt.source)
		})
	}
}
