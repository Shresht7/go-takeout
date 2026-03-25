package photos

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Shresht7/go-takeout/helpers"
)

// The metadata subcommand is a utility to read and display the metadata from a given media file or album directory.
func GetMetadata(arguments []string) {
	file := arguments[0]

	extension := filepath.Ext(file)

	stat, err := os.Stat(file)
	if os.IsNotExist(err) {
		fmt.Printf("File does not exist: %s\n", file)
		return
	}

	if stat.IsDir() {
		metadataFile := filepath.Join(file, "metadata.json")
		if _, err := os.Stat(metadataFile); os.IsNotExist(err) {
			fmt.Printf("Metadata file does not exist in directory: %s\n", metadataFile)
			return
		}
		file = metadataFile
	} else if extension != ".json" {
		file = deriveMetadataJsonPath(file)
		if _, err := os.Stat(file); os.IsNotExist(err) {
			fmt.Printf("Metadata file does not exist for media file: %s\n", file)
			return
		}
	}

	baseName := filepath.Base(file)
	if baseName == "metadata.json" {
		var albumMetadata AlbumMetadata
		err := helpers.ReadJsonFile(file, &albumMetadata)
		if err != nil {
			fmt.Printf("Error reading album metadata: %v\n", err)
			return
		}
		fmt.Println(albumMetadata.String())
	} else {
		var imageMetadata ImageMetadata
		err := helpers.ReadJsonFile(file, &imageMetadata)
		if err != nil {
			fmt.Printf("Error reading image metadata: %v\n", err)
			return
		}
		fmt.Println(imageMetadata.String())
	}
}
