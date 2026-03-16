package process

import (
	"fmt"
	"go-brainz/model"
)

func printAll(artists []model.Artist) {
	for _, artist := range artists {
		fmt.Printf("[%s] %s \n", artist.Folder, artist.Name)
		for _, album := range artist.Albums {
			fmt.Printf("    %s \n", album.Name)
		}
	}
}

func printAlbum(album model.Album) {
	fmt.Println(album.Folder)
	fmt.Println(album.Name)
	fmt.Println(album.Year)
	// fmt.Println(album.Tracks)
}
