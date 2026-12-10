package main

import "time"

type Video struct {
	ID    string    `json:"id"`
	Name  string    `json:"name"`
	File  string    `json:"file"`
	Added time.Time `json:"added"`
}
type Bookmark struct {
	ID        string    `json:"id"`
	VideoID   string    `json:"videoId"`
	Title     string    `json:"title"`
	Note      string    `json:"note"`
	Time      float64   `json:"time"`
	Color     string    `json:"color"`
	TextColor string    `json:"textColor"`
	FontSize  int       `json:"fontSize"`
	Font      string    `json:"font"`
	Created   time.Time `json:"created"`
}
type State struct {
	Videos    []Video    `json:"videos"`
	Bookmarks []Bookmark `json:"bookmarks"`
	Output    string     `json:"output"`
}
