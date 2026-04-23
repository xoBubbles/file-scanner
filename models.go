package main

import "time"

type FileInfo struct {
	Path     string
	Size     int64
	ModTime  time.Time
	IsHidden bool
	Ext      string
}

type Finding struct {
	Path   string
	Reason string
}
