package photos

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/Shresht7/go-takeout/helpers"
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

func (m ImageMetadata) String() string {
	s := strings.Builder{}
	t := tabwriter.NewWriter(&s, 0, 0, 2, ' ', 0)
	fmt.Fprintf(t, "Title:\t%s\n", m.Title)
	fmt.Fprintf(t, "Description:\t%s\n", m.Description)
	fmt.Fprintf(t, "Favorited:\t%t\n", m.Favorited)
	fmt.Fprintf(t, "Image Views:\t%d\n", m.ImageViews)
	fmt.Fprintf(t, "Creation Time:\t%s\n", m.CreationTime)
	fmt.Fprintf(t, "Photo Taken Time:\t%s\n", m.PhotoTakenTime)
	t.Flush()
	fmt.Fprintf(&s, "\n")

	fmt.Fprintf(&s, "GeoData:\n")
	for line := range strings.SplitSeq(m.GeoData.String(), "\n") {
		fmt.Fprintf(&s, "  %s\n", line)
	}

	fmt.Fprintf(&s, "GeoDataExif:\n")
	for line := range strings.SplitSeq(m.GeoDataExif.String(), "\n") {
		fmt.Fprintf(&s, "  %s\n", line)
	}

	fmt.Fprintf(&s, "People:\n")
	for i, person := range m.People {
		fmt.Fprintf(&s, "  %d. %s\n", i+1, person.Name)
	}
	fmt.Fprintf(&s, "\n")

	if m.GooglePhotosOrigin != (GooglePhotosOrigin{}) {
		fmt.Fprintf(&s, "Google Photos Origin:\n")
	}
	if m.AppSource != (AppSource{}) {
		fmt.Fprintf(&s, "\nApp Source:\n%s\n\n", m.AppSource)
	}

	fmt.Fprintf(&s, "URL: %s\n", m.Url)
	return s.String()
}

type Timestamp struct {
	Timestamp int64  `json:"timestamp,string"`
	Formatted string `json:"formatted"`
}

func (t Timestamp) String() string {
	return t.Formatted
}

type GeoData struct {
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	Altitude      float64 `json:"altitude"`
	LatitudeSpan  float64 `json:"latitudeSpan"`
	LongitudeSpan float64 `json:"longitudeSpan"`
}

// IsZero reports whether the GeoData has no meaningful coordinates (i.e., both latitude and longitude are zero).
// Google uses (0.0, 0.0) for both lat and long when the location is unknown.
func (g GeoData) IsZero() bool {
	return g.Latitude == 0 && g.Longitude == 0
}

func (g GeoData) String() string {
	s := strings.Builder{}
	t := tabwriter.NewWriter(&s, 0, 0, 2, ' ', 0)
	fmt.Fprintf(t, "Latitude:\t%f\n", g.Latitude)
	fmt.Fprintf(t, "Longitude:\t%f\n", g.Longitude)
	fmt.Fprintf(t, "Altitude:\t%f\n", g.Altitude)
	fmt.Fprintf(t, "Latitude Span:\t%f\n", g.LatitudeSpan)
	fmt.Fprintf(t, "Longitude Span:\t%f\n", g.LongitudeSpan)
	t.Flush()
	return s.String()
}

type People struct {
	Name string `json:"name"`
}

func (p People) String() string {
	return p.Name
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

func (g GooglePhotosOrigin) String() string {
	s := strings.Builder{}
	t := tabwriter.NewWriter(&s, 0, 0, 2, ' ', 0)
	if g.MobileUpload.DeviceType != "" {
		fmt.Fprintf(&s, "Mobile Upload:\n")
		fmt.Fprintf(t, "Device Type:\t%s\n", g.MobileUpload.DeviceType)
		fmt.Fprintf(t, "Local Folder Name:\t%s\n", g.MobileUpload.DeviceFolder.LocalFolderName)
		t.Flush()
	}
	if g.Picasa != (struct{}{}) {
		s.WriteString("Picasa\n")
	}
	if g.PhotosDesktopUploader != (struct{}{}) {
		s.WriteString("Photos Desktop Uploader\n")
	}
	if g.Composition.Type != "" {
		fmt.Fprintf(&s, "Composition\n")
		fmt.Fprintf(&s, "  Type: %s\n", g.Composition.Type)
	}
	if g.DriveSync != (struct{}{}) {
		s.WriteString("Drive Sync\n")
	}
	return s.String()
}

type AppSource struct {
	AndroidPackageName string `json:"androidPackageName"`
}

func (a AppSource) String() string {
	return fmt.Sprintf("Android Package Name: %s", a.AndroidPackageName)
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

func (m AlbumMetadata) String() string {
	s := strings.Builder{}
	t := tabwriter.NewWriter(&s, 0, 0, 2, ' ', 0)
	fmt.Fprintf(t, "Title:\t%s\n", m.Title)
	fmt.Fprintf(t, "Description:\t%s\n", m.Description)
	fmt.Fprintf(t, "Access:\t%v\n", m.Access)
	fmt.Fprintf(t, "Date:\t%s\n", m.Date)
	if m.Enrichments.NarrativeEnrichment.Text != "" {
		fmt.Fprintf(t, "Narrative Enrichment:\n%s\n", m.Enrichments.NarrativeEnrichment)
	}
	if m.Enrichments.LocationEnrichment.Location.Name != "" {
		fmt.Fprintf(t, "Location Enrichment:\n%s\n", m.Enrichments.LocationEnrichment)
	}
	if m.Enrichments.MapEnrichment.Origin.Name != "" || m.Enrichments.MapEnrichment.Destination.Name != "" {
		fmt.Fprintf(t, "Map Enrichment:\n%s\n", m.Enrichments.MapEnrichment)
	}
	t.Flush()
	return s.String()
}

type NarrativeEnrichment struct {
	Text string `json:"text"`
}

func (n NarrativeEnrichment) String() string {
	return n.Text
}

type LocationEnrichment struct {
	Location Location `json:"location"`
}

func (l LocationEnrichment) String() string {
	return l.Location.String()
}

type MapEnrichment struct {
	Origin      Location `json:"origin"`
	Destination Location `json:"destination"`
}

func (m MapEnrichment) String() string {
	s := strings.Builder{}
	s.WriteString("Origin:\n")
	s.WriteString("\t" + m.Origin.String())
	s.WriteString("\nDestination:\n")
	s.WriteString("\t" + m.Destination.String())
	return s.String()
}

type Location struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	LatitudeE7  int    `json:"latitudeE7"`
	LongitudeE7 int    `json:"longitudeE7"`
}

func (l Location) String() string {
	s := strings.Builder{}
	t := tabwriter.NewWriter(&s, 0, 0, 2, ' ', 0)
	fmt.Fprintf(t, "Name:\t%s\n", l.Name)
	fmt.Fprintf(t, "Description:\t%s\n", l.Description)
	fmt.Fprintf(t, "LatitudeE7:\t%d\n", l.LatitudeE7)
	fmt.Fprintf(t, "LongitudeE7:\t%d\n", l.LongitudeE7)
	t.Flush()
	return s.String()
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
