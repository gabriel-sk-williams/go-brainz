package model

type Track struct {
	File      string
	Name      string
	Extension string
}

type Album struct {
	Folder string
	Name   string
	Year   int
	Tracks []Track
}

type Artist struct {
	Folder string
	Name   string
	Albums []Album
}
