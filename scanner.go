package main

import (
	"io/fs"
	"path/filepath"
	"strings"
)

func ScanDirectory(root string) ([]FileInfo, error) {
	var files []FileInfo

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {

		// WalkDir hits error->Skip entry
		if err != nil {
			return nil
		}

		// Skip dirs
		if d.IsDir() {
			return nil
		}

		// Get fileinfo
		info, err := d.Info()
		if err != nil {
			return nil
		}

		// Get hidden files+extensions
		isHidden := strings.HasPrefix(d.Name(), ".")
		ext := filepath.Ext(d.Name())

		file := FileInfo{
			Path:     path,
			Size:     info.Size(),
			ModTime:  info.ModTime(),
			IsHidden: isHidden,
			Ext:      ext,
		}

		files = append(files, file)

		return nil
	})

	return files, err
}
