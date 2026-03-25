package photos

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"text/tabwriter"
)

// --------------
// IMAGE METADATA
// --------------

type ImageMetadata struct {
	Title              string             `json:"title"`
	Description        string             `json:"description"`
	ImageViews         int                `json:"imageViews,string"`
	CreationTime       Timestamp          `json:"creationTime"`
	PhotoTakenTime     Timestamp          `json:"photoTakenTime"`
	GeoData            GeoData            `json:"geoData"`
	GeoDataExif        GeoData            `json:"geoDataExif"`
	People             []People           `json:"people"`
	Url                string             `json:"url"`
	GooglePhotosOrigin GooglePhotosOrigin `json:"googlePhotosOrigin"`
	Favorited          bool               `json:"favorited"`
	AppSource          AppSource          `json:"appSource"`
}

type Timestamp struct {
	Timestamp int64  `json:"timestamp,string"`
	Formatted string `json:"formatted"`
}

type GeoData struct {
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	Altitude      float64 `json:"altitude"`
	LatitudeSpan  float64 `json:"latitudeSpan"`
	LongitudeSpan float64 `json:"longitudeSpan"`
}

type People struct {
	Name string `json:"name"`
}

type GooglePhotosOrigin struct {
	MobileUpload struct {
		DeviceFolder struct {
			LocalFolderName string `json:"localFolderName"`
		} `json:"deviceFolder"`
		DeviceType string `json:"deviceType"`
	} `json:"mobileUpload"`
	Picasa                struct{} `json:"picasa"`
	PhotosDesktopUploader struct{} `json:"photosDesktopUploader"`
	Composition           struct {
		Type string `json:"type"`
	} `json:"composition"`
	DriveSync struct{} `json:"driveSync"`
}

type AppSource struct {
	AndroidPackageName string `json:"androidPackageName"`
}

// --------------
// ALBUM METADATA
// --------------

type AlbumMetadata struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Access      any       `json:"access"`
	Date        Timestamp `json:"date"`
	Enrichments struct {
		NarrativeEnrichment NarrativeEnrichment `json:"narrativeEnrichment"`
		LocationEnrichment  LocationEnrichment  `json:"locationEnrichment"`
		MapEnrichment       MapEnrichment       `json:"mapEnrichment"`
	} `json:"enrichments"`
}

type NarrativeEnrichment struct {
	Text string `json:"text"`
}

type LocationEnrichment struct {
	Location Location `json:"location"`
}

type MapEnrichment struct {
	Origin      Location `json:"origin"`
	Destination Location `json:"destination"`
}

type Location struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	LatitudeE7  int    `json:"latitudeE7"`
	LongitudeE7 int    `json:"longitudeE7"`
}

// -------------------
// METADATA SUBCOMMAND
// -------------------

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
		err := readJsonFile(file, &albumMetadata)
		if err != nil {
			fmt.Printf("Error reading album metadata: %v\n", err)
			return
		}
		printAlbumMetadata(albumMetadata)
	} else {
		var imageMetadata ImageMetadata
		err := readJsonFile(file, &imageMetadata)
		if err != nil {
			fmt.Printf("Error reading image metadata: %v\n", err)
			return
		}
		printImageMetadata(imageMetadata)
	}
}

func readJsonFile(filePath string, v any) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("error reading file: %w", err)
	}

	err = json.Unmarshal(data, v)
	if err != nil {
		return fmt.Errorf("error unmarshaling JSON: %w", err)
	}
	return nil
}

func printImageMetadata(metadata ImageMetadata) {
	t := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(t, "Title:\t%s\n", metadata.Title)
	fmt.Fprintf(t, "Description:\t%s\n", metadata.Description)
	fmt.Fprintf(t, "Favorited:\t%t\n", metadata.Favorited)
	fmt.Fprintf(t, "Image Views:\t%d\n", metadata.ImageViews)
	fmt.Fprintf(t, "Creation Time:\t%s\n", metadata.CreationTime.Formatted)
	fmt.Fprintf(t, "Photo Taken Time:\t%s\n", metadata.PhotoTakenTime.Formatted)

	fmt.Fprintf(t, "GeoData:\n")
	fmt.Fprintf(t, "  Latitude:\t%f\n", metadata.GeoData.Latitude)
	fmt.Fprintf(t, "  Longitude:\t%f\n", metadata.GeoData.Longitude)
	fmt.Fprintf(t, "  Altitude:\t%f\n", metadata.GeoData.Altitude)
	fmt.Fprintf(t, "  Latitude Span:\t%f\n", metadata.GeoData.LatitudeSpan)
	fmt.Fprintf(t, "  Longitude Span:\t%f\n", metadata.GeoData.LongitudeSpan)

	fmt.Fprintf(t, "GeoDataExif:\n")
	fmt.Fprintf(t, "  Latitude:\t%f\n", metadata.GeoDataExif.Latitude)
	fmt.Fprintf(t, "  Longitude:\t%f\n", metadata.GeoDataExif.Longitude)
	fmt.Fprintf(t, "  Altitude:\t%f\n", metadata.GeoDataExif.Altitude)
	fmt.Fprintf(t, "  Latitude Span:\t%f\n", metadata.GeoDataExif.LatitudeSpan)
	fmt.Fprintf(t, "  Longitude Span:\t%f\n", metadata.GeoDataExif.LongitudeSpan)

	fmt.Fprintf(t, "People:\n")
	for i, person := range metadata.People {
		fmt.Fprintf(t, "  %d. %s\n", i+1, person.Name)
	}

	fmt.Fprintf(t, "URL:\t%s\n", metadata.Url)
	t.Flush()
}

func printAlbumMetadata(metadata AlbumMetadata) {
	t := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintf(t, "Title:\t%s\n", metadata.Title)
	fmt.Fprintf(t, "Description:\t%s\n", metadata.Description)
	fmt.Fprintf(t, "Date:\t%s\n", metadata.Date.Formatted)
	fmt.Fprintf(t, "Narrative Enrichment:\t%s\n", metadata.Enrichments.NarrativeEnrichment.Text)
	fmt.Fprintf(t, "Location Enrichment:\t%s\n", metadata.Enrichments.LocationEnrichment.Location.Name)
	fmt.Fprintf(t, "Map Enrichment:\n")
	fmt.Fprintf(t, "  Origin:\t%s\n", metadata.Enrichments.MapEnrichment.Origin.Name)
	fmt.Fprintf(t, "  Destination:\t%s\n", metadata.Enrichments.MapEnrichment.Destination.Name)
	t.Flush()
}
