package main

import "errors"

type audioState struct {
	Available bool    `json:"available"`
	Volume    int     `json:"volume"`
	Muted     bool    `json:"muted"`
	Peak      float32 `json:"peak"`
	Meter     bool    `json:"meter"`
}
type playbackState struct {
	Available bool   `json:"available"`
	Title     string `json:"title"`
	Artist    string `json:"artist"`
	Source    string `json:"source"`
	ID        string `json:"id"`
	Status    string `json:"status"`
	Next      bool   `json:"next"`
	Previous  bool   `json:"previous"`
	CanPlay   bool   `json:"canPlay"`
	CanPause  bool   `json:"canPause"`
	Toggle    bool   `json:"toggle"`
	Playing   bool   `json:"playing"`
	Seekable  bool   `json:"seekable"`
	Position  int    `json:"position"`
	Duration  int    `json:"duration"`
	Error     string `json:"error,omitempty"`
}

var errMedia = errors.New("Media action unavailable or unsupported by active player")
