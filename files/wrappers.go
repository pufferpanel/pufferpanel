package files

import (
	"io/fs"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

type FileInfo struct {
	fs.FileInfo

	name    string
	size    int64
	mode    os.FileMode
	modTime time.Time
}

func NewFileInfo(name string, o *unix.Stat_t) fs.FileInfo {
	fi := &FileInfo{}

	fi.name = name
	fi.size = o.Size
	fi.mode = os.FileMode(o.Mode)
	fi.modTime = time.Unix(o.Mtim.Sec, o.Mtim.Nsec)

	return fi
}

func (fi *FileInfo) Name() string {
	return fi.name
}
func (fi *FileInfo) Size() int64 {
	return fi.size
}
func (fi *FileInfo) Mode() os.FileMode {
	return fi.mode
}
func (fi *FileInfo) ModTime() time.Time {
	return fi.modTime
}
func (fi *FileInfo) IsDir() bool {
	return fi.Mode().IsDir()
}
func (fi *FileInfo) Sys() any {
	return nil
}
