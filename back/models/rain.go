package models

import (
	"time"
)

type RainType int

const (
	MagnetRain RainType = iota
	TorrentFileRain
)

type RainDrop struct {
	Type       RainType
	File       string
	MagnetLink string
	CreatedAt  time.Time
}

type RainDropInstance struct {
	TorrentId        int
	DownloadedAmount float32
	DownloadRate     float32
	UploadRate       float32
}
