package main

import (
	"io/fs"
	"path/filepath"
)

type FileInfo struct {
	Path string
	Size int64
}

func ScanDirectory(root string) ([]FileInfo, error){
	var files []FileInfo

	err := 
}