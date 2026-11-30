package dupfinder

import (
	"io/fs"
	"path/filepath"
)

type FileInfo struct {
	Path string
	Size int64
}

func ScanDirectory(root string) ([]FileInfo, error) {
	var files []FileInfo

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		checkError(err)

		if entry.IsDir() {
			return nil
		}

		info, err := entry.Info()
		checkError(err)

		files = append(files, FileInfo{
			Path: path,
			Size: info.Size(),
		})

		return nil
	})

	checkError(err)

	return files, nil
}
