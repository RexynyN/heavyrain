package models

import "time"

type RainType int

const (
	MagnetRain RainType = iota
	TorrentFileRain
)

type Rain struct {
	Type       RainType
	File       string
	MagnetLink string
	CreatedAt  time.Time
}
