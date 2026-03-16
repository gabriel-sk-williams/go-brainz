package process

import (
	"encoding/json"
	"fmt"
	"go-brainz/config"
	"go-brainz/model"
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

	if matches != nil {
		name := strings.TrimSpace(matches[1])
		year, err := strconv.Atoi(matches[2])
		if err != nil {
			return "", 0, err
		}
		return name, year, nil
	}

	// fallback: no year, just use folder name
	return folder, 0, nil
}

func SyncLibrary() {

	entries, err := os.ReadDir(config.MusicRoot)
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

	/*
		// limit for testing
		if len(artists) > 26 {
			artists = artists[:26]
		}
	*/

	for i, artist := range artists {

		artistPath := filepath.Join(config.MusicRoot, artists[i].Folder)
		albumEntries, err := os.ReadDir(artistPath)
		checkFatal(err)

		for _, e := range albumEntries {
			if e.IsDir() {

				albumFolder := e.Name()
				name, year, err := getAlbumInfo(albumFolder)
				check(err)

				albumPath := filepath.Join(config.MusicRoot, artist.Folder, albumFolder)

				tracks, err := collectTracks(albumPath)
				checkFatal(err)

				album := model.Album{
					Name:   name,
					Year:   year,
					Folder: albumFolder,
					Tracks: tracks,
				}

				artists[i].Albums = append(artists[i].Albums, album)
			}
		}
	}

	// printAll(artists)

	for _, a := range artists {
		err := saveArtistJSON(a)
		checkFatal(err)
	}
}

func collectTracks(albumPath string) ([]model.Track, error) {

	var tracks []model.Track

	err := filepath.WalkDir(albumPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// skip directories
		if d.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext != ".flac" && ext != ".mp3" {
			fmt.Println(ext)
			return nil
		}

		// relative path preserves disc folders
		relPath, err := filepath.Rel(albumPath, path)
		check(err)

		name := strings.TrimSuffix(relPath, ext)

		tracks = append(tracks, model.Track{
			File:      relPath, // relative path including disc folder
			Name:      name,
			Extension: ext,
		})

		return nil
	})

	return tracks, err
}

func saveArtistJSON(a model.Artist) error {
	filePath := filepath.Join("json", a.Folder+".json")

	f, err := os.Create(filePath)
	check(err)

	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")

	// fmt.Printf("%s saved \n", filePath)

	return enc.Encode(a)
}
