package files

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

var sfp FileServer
var tmpDir string

type fileTest struct {
	Name     string
	Path     string
	FilePath string
}

var standardFiles = []fileTest{
	{
		Name:     "basic",
		Path:     "basic",
		FilePath: "basic",
	},
	{
		Name:     "subfolder",
		Path:     "subfolder/basic",
		FilePath: "subfolder/basic",
	},
	{
		Name:     "root",
		Path:     "/root/file",
		FilePath: "root/file",
	},
	{
		Name:     "escalation",
		Path:     "../../escalate-up",
		FilePath: "escalate-up",
	},
	{
		Name:     "messypath",
		Path:     "/./test/../../../odd-path",
		FilePath: "odd-path",
	},
}

func TestMain(m *testing.M) {
	var err error
	tmpDir, err = os.MkdirTemp("", "pufferpanel-fs-test-*")
	if err != nil {
		panic(err)
	}

	defer os.RemoveAll(tmpDir)

	sfp, err = NewFileServer(tmpDir, 0, 0, false)
	if err != nil {
		panic(err)
	}

	m.Run()
}

func Test_fileServer_Chmod(t *testing.T) {
	type args struct {
		path string
		mode os.FileMode
	}
	type test struct {
		name     string
		args     args
		wantErr  assert.ErrorAssertionFunc
		filepath string
	}

	var tests = []test{}

	for _, v := range standardFiles {
		tests = append(tests, test{
			name: v.Name,
			args: args{
				path: v.Path,
				mode: 0755,
			},
			wantErr:  assert.NoError,
			filepath: v.FilePath,
		})
	}

	os.Mkdir(filepath.Join(tmpDir, "chmod"), 0777)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filePath := filepath.Join(tmpDir, tt.filepath)

			dir, _ := filepath.Split(filePath)

			if dir != "" {
				os.MkdirAll(dir, 0777)
			}

			f, err := os.OpenFile(filePath, os.O_CREATE, 0644)
			if err != nil {
				t.Fatal(err)
				return
			}
			f.Close()

			err = sfp.Chmod(tt.args.path, tt.args.mode)
			if !tt.wantErr(t, err, fmt.Sprintf("Chmod(%v, %v)", tt.args.path, tt.args.mode)) {
				return
			}

			fi, err := os.Stat(filePath)
			if err != nil {
				t.Fatal(err)
				return
			}

			if !assert.Equal(t, tt.args.mode.String(), fi.Mode().String()) {
				return
			}
			os.Remove(filePath)
		})
	}
}

func Test_fileServer_Copy(t *testing.T) {
	type args struct {
		sourceFileServer FileServer
		sourcePath       string
		targetPath       string
	}
	tests := []struct {
		name    string
		args    args
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, sfp.Copy(tt.args.sourceFileServer, tt.args.sourcePath, tt.args.targetPath), fmt.Sprintf("Copy(%v, %v, %v)", tt.args.sourceFileServer, tt.args.sourcePath, tt.args.targetPath))
		})
	}
}

func Test_fileServer_Create(t *testing.T) {
	type args struct {
		name string
	}
	tests := []struct {
		name    string
		args    args
		want    *os.File
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := sfp.Create(tt.args.name)
			if !tt.wantErr(t, err, fmt.Sprintf("Create(%v)", tt.args.name)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Create(%v)", tt.args.name)
		})
	}
}

func Test_fileServer_CreateTemp(t *testing.T) {
	type args struct {
		dir     string
		pattern string
	}
	tests := []struct {
		name    string
		args    args
		want    *os.File
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := sfp.CreateTemp(tt.args.dir, tt.args.pattern)
			if !tt.wantErr(t, err, fmt.Sprintf("CreateTemp(%v, %v)", tt.args.dir, tt.args.pattern)) {
				return
			}
			assert.Equalf(t, tt.want, got, "CreateTemp(%v, %v)", tt.args.dir, tt.args.pattern)
		})
	}
}

func Test_fileServer_Glob(t *testing.T) {
	type args struct {
		pattern string
	}
	tests := []struct {
		name    string
		args    args
		want    []string
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := sfp.Glob(tt.args.pattern)
			if !tt.wantErr(t, err, fmt.Sprintf("Glob(%v)", tt.args.pattern)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Glob(%v)", tt.args.pattern)
		})
	}
}

func Test_fileServer_Lstat(t *testing.T) {
	type args struct {
		path string
	}
	tests := []struct {
		name    string
		args    args
		want    fs.FileInfo
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := sfp.Lstat(tt.args.path)
			if !tt.wantErr(t, err, fmt.Sprintf("Lstat(%v)", tt.args.path)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Lstat(%v)", tt.args.path)
		})
	}
}

func Test_fileServer_Mkdir(t *testing.T) {
	type args struct {
		path string
		mode os.FileMode
	}
	tests := []struct {
		name    string
		args    args
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, sfp.Mkdir(tt.args.path, tt.args.mode), fmt.Sprintf("Mkdir(%v, %v)", tt.args.path, tt.args.mode))
		})
	}
}

func Test_fileServer_MkdirAll(t *testing.T) {
	type args struct {
		path string
		mode os.FileMode
	}
	tests := []struct {
		name    string
		args    args
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, sfp.MkdirAll(tt.args.path, tt.args.mode), fmt.Sprintf("MkdirAll(%v, %v)", tt.args.path, tt.args.mode))
		})
	}
}

func Test_fileServer_Open(t *testing.T) {
	type args struct {
		name string
	}
	tests := []struct {
		name    string
		args    args
		want    fs.File
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := sfp.Open(tt.args.name)
			if !tt.wantErr(t, err, fmt.Sprintf("Open(%v)", tt.args.name)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Open(%v)", tt.args.name)
		})
	}
}

func Test_fileServer_OpenFile(t *testing.T) {
	type args struct {
		path  string
		flags int
		mode  os.FileMode
	}
	tests := []struct {
		name    string
		args    args
		want    *os.File
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := sfp.OpenFile(tt.args.path, tt.args.flags, tt.args.mode)
			if !tt.wantErr(t, err, fmt.Sprintf("OpenFile(%v, %v, %v)", tt.args.path, tt.args.flags, tt.args.mode)) {
				return
			}
			assert.Equalf(t, tt.want, got, "OpenFile(%v, %v, %v)", tt.args.path, tt.args.flags, tt.args.mode)
		})
	}
}

func Test_fileServer_ReadDir(t *testing.T) {
	type args struct {
		name string
	}
	tests := []struct {
		name    string
		args    args
		want    []fs.DirEntry
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := sfp.ReadDir(tt.args.name)
			if !tt.wantErr(t, err, fmt.Sprintf("ReadDir(%v)", tt.args.name)) {
				return
			}
			assert.Equalf(t, tt.want, got, "ReadDir(%v)", tt.args.name)
		})
	}
}

func Test_fileServer_ReadFile(t *testing.T) {
	type args struct {
		name string
	}
	tests := []struct {
		name    string
		args    args
		want    []byte
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := sfp.ReadFile(tt.args.name)
			if !tt.wantErr(t, err, fmt.Sprintf("ReadFile(%v)", tt.args.name)) {
				return
			}
			assert.Equalf(t, tt.want, got, "ReadFile(%v)", tt.args.name)
		})
	}
}

func Test_fileServer_Remove(t *testing.T) {
	type args struct {
		path string
	}
	tests := []struct {
		name    string
		args    args
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, sfp.Remove(tt.args.path), fmt.Sprintf("Remove(%v)", tt.args.path))
		})
	}
}

func Test_fileServer_RemoveAll(t *testing.T) {
	type args struct {
		path string
	}
	tests := []struct {
		name    string
		args    args
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, sfp.RemoveAll(tt.args.path), fmt.Sprintf("RemoveAll(%v)", tt.args.path))
		})
	}
}

func Test_fileServer_Rename(t *testing.T) {
	type args struct {
		source string
		target string
	}
	tests := []struct {
		name    string
		args    args
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, sfp.Rename(tt.args.source, tt.args.target), fmt.Sprintf("Rename(%v, %v)", tt.args.source, tt.args.target))
		})
	}
}

func Test_fileServer_Stat(t *testing.T) {
	type args struct {
		name string
	}
	tests := []struct {
		name    string
		args    args
		want    fs.FileInfo
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := sfp.Stat(tt.args.name)
			if !tt.wantErr(t, err, fmt.Sprintf("Stat(%v)", tt.args.name)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Stat(%v)", tt.args.name)
		})
	}
}

func Test_fileServer_Symlink(t *testing.T) {
	type args struct {
		oldpath string
		newpath string
	}
	tests := []struct {
		name    string
		args    args
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, sfp.Symlink(tt.args.oldpath, tt.args.newpath), fmt.Sprintf("Symlink(%v, %v)", tt.args.oldpath, tt.args.newpath))
		})
	}
}

func Test_fileServer_WriteFile(t *testing.T) {
	type args struct {
		name    string
		content []byte
		mode    os.FileMode
	}
	tests := []struct {
		name    string
		args    args
		wantErr assert.ErrorAssertionFunc
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, sfp.WriteFile(tt.args.name, tt.args.content, tt.args.mode), fmt.Sprintf("WriteFile(%v, %v, %v)", tt.args.name, tt.args.content, tt.args.mode))
		})
	}
}
