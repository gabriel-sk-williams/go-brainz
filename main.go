package main

import (
	"fmt"
	p "go-brainz/process"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go [workflow]")
		fmt.Println("Available workflows: sync, fetch, tag")
		return
	}

	workflow := os.Args[1]

	switch workflow {
	case "sync":
		p.SyncLibrary()
	case "fetch":
		p.FetchMusicBrainz()
	case "tag":
		p.WriteTags()
	default:
		fmt.Println("Unknown workflow:", workflow)
	}
}
