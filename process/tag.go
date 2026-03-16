package process

import (
	"encoding/json"
	"errors"
	"fmt"
	"go-brainz/config"
	"go-brainz/model"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/go-flac/flacvorbis"
	"github.com/go-flac/go-flac"
)

func TagAll() {
	jsonDir := "json"

	files, err := os.ReadDir(jsonDir)
	checkFatal(err)

	for _, f := range files {
		jsonPath := filepath.Join(jsonDir, f.Name())
		fmt.Println("Tagging artist:", jsonPath)

		//err := InspectFlacTags(jsonPath)
		err := WriteFlacTags(jsonPath)
		if err != nil {
			fmt.Println("Error tagging", jsonPath, ":", err)
			continue
		}
	}
}

func WriteTags(jsonPath string) {
	err := WriteFlacTags(jsonPath)
	checkFatal(err)
}

func InspectTags(jsonPath string) {
	err := InspectFlacTags(jsonPath)
	checkFatal(err)
}

/*
VORBIS field names:
	TITLE - Track/Work name
	VERSION - The version field may be used to differentiate multiple versions of the same track title in a single collection. (e.g. remix info)
	ALBUM - The collection name to which this track belongs
	TRACKNUMBER - The track number of this piece if part of a specific larger collection or album
	ARTIST - The artist generally considered responsible for the work. In popular music this is usually the performing band or singer. For classical music it would be the composer. For an audio book it would be the author of the original text.
	PERFORMER - The artist(s) who performed the work. In classical music this would be the conductor, orchestra, soloists. In an audio book it would be the actor who did the reading. In popular music this is typically the same as the ARTIST and is omitted.
	COPYRIGHT - Copyright attribution, e.g., '2001 Nobody's Band' or '1999 Jack Moffitt'
	LICENSE - License information, for example, 'All Rights Reserved', 'Any Use Permitted', a URL to a license such as a Creative Commons license (e.g. "creativecommons.org/licenses/by/4.0/"), or similar.
	ORGANIZATION - Name of the organization producing the track (i.e. the 'record label')
	DESCRIPTION - A short text description of the contents
	GENRE - A short text indication of music genre
	DATE - Date the track was recorded
	LOCATION - Location where track was recorded
	CONTACT - Contact information for the creators or distributors of the track. This could be a URL, an email address, the physical address of the producing label.
	ISRC - ISRC number for the track; see the ISRC intro page for more information on ISRC numbers.
*/

func InspectFlacTags(jsonPath string) error {

	var artist model.Artist

	data, err := os.ReadFile(jsonPath)
	check(err)

	err = json.Unmarshal(data, &artist)
	check(err)

	for _, album := range artist.Albums {

		printAlbum(album)

		for _, track := range album.Tracks {

			if track.Extension != ".flac" {
				continue
			}

			trackPath := filepath.Join(
				config.MusicRoot,
				artist.Folder,
				album.Folder,
				track.File,
			)

			f, err := flac.ParseFile(trackPath)
			check(err)

			for _, block := range f.Meta {

				if block.Type == flac.VorbisComment {

					vc, err := flacvorbis.ParseFromMetaDataBlock(*block)
					if err != nil {
						fmt.Println("Vorbis parse error:", err)
						continue
					}

					artistTag, _ := vc.Get("ARTIST")
					albumTag, _ := vc.Get("ALBUM")
					dateTag, _ := vc.Get("DATE")
					trackNumberTag, _ := vc.Get("TRACKNUMBER")
					titleTag, _ := vc.Get("TITLE")

					fmt.Println("ARTIST:", artistTag)
					fmt.Println("ALBUM:", albumTag)
					fmt.Println("DATE:", dateTag)
					fmt.Println("TRACKNUMBER:", trackNumberTag)
					fmt.Println("TITLE:", titleTag)
				}
			}
		}
	}

	return nil
}

func WriteFlacTags(jsonPath string) error {

	var artist model.Artist

	data, err := os.ReadFile(jsonPath)
	check(err)

	err = json.Unmarshal(data, &artist)
	check(err)

	for _, album := range artist.Albums {

		printAlbum(album)

		for _, track := range album.Tracks {

			if track.Extension != ".flac" {
				continue
			}

			trackPath := filepath.Join(
				config.MusicRoot,
				artist.Folder,
				album.Folder,
				track.File,
			)

			// trackNumber, title, err := parseTrackFileName(track.File)

			f, err := flac.ParseFile(trackPath)
			if err != nil {
				fmt.Println("Skipping invalid FLAC:", trackPath, err)
				continue
			}

			for i, block := range f.Meta {

				if block.Type == flac.VorbisComment {

					vc, err := flacvorbis.ParseFromMetaDataBlock(*block)
					check(err)

					setVorbisTag(vc, "ARTIST", artist.Name)
					setVorbisTag(vc, "ALBUM", album.Name)
					if album.Year > 1000 {
						setVorbisTag(vc, "DATE", fmt.Sprintf("%d", album.Year))
					}

					//setVorbisTag(vc, "TRACKNUMBER", trackNumber)
					//setVorbisTag(vc, "TITLE", title)

					meta := vc.Marshal()
					f.Meta[i] = &meta

					err = f.Save(trackPath)
					check(err)

					break
				}
			}
		}
	}

	return nil
}

func parseTrackFileName(fileName string) (trackNumber, title string, err error) {
	ext := filepath.Ext(fileName)
	base := strings.TrimSuffix(fileName, ext)

	// regex: optional leading number and dash
	re := regexp.MustCompile(`^(\d+)\s*-\s*(.+)$`)
	matches := re.FindStringSubmatch(base)

	if len(matches) == 3 {
		return matches[1], matches[2], nil
	}

	// fallback: no track number, just use name
	if base != "" {
		return "", base, nil
	}

	return "", "", errors.New("cannot parse track name")
}

func setVorbisTag(vc *flacvorbis.MetaDataBlockVorbisComment, key, val string) error {

	existing, _ := vc.Get(key)

	if len(existing) > 0 && existing[0] == val {
		fmt.Println("existing", existing)
		return nil
	}

	return vc.Add(key, val)
}

/*
func writeFlacTags(trackPath, artist, album string, year int) error {

	f, err := flac.ParseFile(trackPath)
	if err != nil {
		return err
	}

	var vc *flacvorbis.MetaDataBlockVorbisComment

	// locate existing Vorbis block
	for _, block := range f.Meta {
		if block.Type == flac.VorbisComment {
			vc, err = flacvorbis.ParseFromMetaDataBlock(*block)
			if err != nil {
				return err
			}
			break
		}
	}

	// create one if missing
	if vc == nil {
		vc = flacvorbis.New()
	}

	vc.Add("ARTIST", artist)
	vc.Add("ALBUM", album)
	vc.Add("DATE", fmt.Sprintf("%d", year))

	meta := vc.Marshal()

	// replace or append metadata block
	replaced := false
	for i, block := range f.Meta {
		if block.Type == flac.VorbisComment {
			f.Meta[i] = &meta
			replaced = true
			break
		}
	}

	if !replaced {
		f.Meta = append(f.Meta, &meta)
	}

	return flac.SaveFile(trackPath, f)
}
*/
