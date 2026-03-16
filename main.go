package main

import (
	"fmt"
	p "go-brainz/process"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go [workflow]")
		fmt.Println("Available workflows: sync, fetch, tag")
		return
	}

	workflow := os.Args[1]

	path := filepath.Join("json", "Ahmad Jamal.json")

	switch workflow {
	case "sync":
		p.SyncLibrary()
	case "fetch":
		p.FetchMusicBrainz()
	case "tag":
		p.TagAll()
	case "write":
		p.WriteTags(path)
	case "inspect":
		p.InspectTags(path)
	default:
		fmt.Println("Unknown workflow:", workflow)
	}
}
