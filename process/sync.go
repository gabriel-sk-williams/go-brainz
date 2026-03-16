package process

import (
	"encoding/json"
	"errors"
	"fmt"
	"go-brainz/model"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

func prefixThe(artist string) string {
	parts := strings.Split(artist, ", ")
	return parts[1] + " " + parts[0]
}

func getArtistName(artistRaw string) string {
	artist := artistRaw
	if strings.Contains(artistRaw, ",") {
		artist = prefixThe(artistRaw)
	}
	return artist
}

func getAlbumInfo(folder string) (string, int, error) {

	re := regexp.MustCompile(`^(.*)\s+\((\d{4})\)$`)
	matches := re.FindStringSubmatch(folder)

	fmt.Println(folder)
	if matches == nil {
		return "", 0, errors.New("invalid album folder format")
	}

	name := strings.TrimSpace(matches[1])

	year, err := strconv.Atoi(matches[2])
	if err != nil {
		return "", 0, err
	}

	return name, year, nil
}

func SyncLibrary() {
	musicRoot := "/mnt/vault/Music"

	entries, err := os.ReadDir(musicRoot)
	checkFatal(err)

	var artists []model.Artist

	for _, e := range entries {
		if e.IsDir() {
			artists = append(artists, model.Artist{
				Name:   getArtistName(e.Name()),
				Folder: e.Name(),
			})
		}
	}

	// limit for testing
	if len(artists) > 26 {
		artists = artists[:26]
	}

	for i := range artists {

		artistPath := filepath.Join(musicRoot, artists[i].Folder)
		entries, err := os.ReadDir(artistPath)
		checkFatal(err)

		for _, e := range entries {
			if e.IsDir() {
				name, year, err := getAlbumInfo(e.Name())

				if err != nil {
					fmt.Println(err)
					fmt.Println(name, year)
				}
				// checkFatal(err)

				album := model.Album{
					Name:   name,
					Year:   year,
					Folder: filepath.Join(e.Name()),
				}

				artists[i].Albums = append(artists[i].Albums, album)
			}
		}
	}

	printAll(artists)

	for _, a := range artists {
		err := saveArtistJSON(a)
		checkFatal(err)
	}

	/*
		for _, artistPath := range artists {
			artistInfo, err := fs.Stat(fs.FS(os.DirFS("/")), artistPath)
			if err != nil || !artistInfo.IsDir() {
				continue
			}
			artistName := filepath.Base(artistPath)

			albums, err := filepath.Glob(filepath.Join(artistPath, "*"))
			if err != nil {
				log.Println("Error reading albums:", err)
				continue
			}

			for _, albumPath := range albums {
				albumInfo, err := fs.Stat(fs.FS(os.DirFS("/")), albumPath)
				if err != nil || !albumInfo.IsDir() {
					continue
				}
				albumName := filepath.Base(albumPath)

				// Collect tracks
				files, err := filepath.Glob(filepath.Join(albumPath, "*"))
				if err != nil {
					log.Println("Error reading tracks:", err)
					continue
				}

				for _, file := range files {
					ext := strings.ToLower(filepath.Ext(file))
					if ext != ".mp3" && ext != ".flac" {
						continue
					}

					trackName := strings.TrimSuffix(filepath.Base(file), ext)
					t := model.Track{
						Path:   file,
						Artist: artistName,
						Album:  albumName,
						Name:   trackName,
						Ext:    ext,
					}
					tracks = append(tracks, t)
				}
			}
		}
	*/

	/*
		// Print all found tracks
		for _, t := range tracks {
			fmt.Printf("[%s] %s - %s (%s)\n", t.Ext, t.Artist, t.Album, t.Name)
		}
	*/
}

func saveArtistJSON(a model.Artist) error {
	filePath := filepath.Join("json", a.Folder+".json")

	f, err := os.Create(filePath)
	check(err)

	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")

	fmt.Printf("%s saved \n", filePath)

	return enc.Encode(a)
}

func printAll(artists []model.Artist) {
	for _, artist := range artists {
		fmt.Printf("[%s] %s \n", artist.Folder, artist.Name)
		for _, album := range artist.Albums {
			fmt.Printf("    %s \n", album.Name)
		}
	}
}

func checkFatal(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func check(err error) {
	if err != nil {
		log.Println("Error:", err)
	}
}
