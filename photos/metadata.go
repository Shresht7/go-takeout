package photos

// --------------
// IMAGE METADATA
// --------------

type ImageMetadata struct {
	Title              string             `json:"title"`
	Description        string             `json:"description"`
	ImageViews         int                `json:"imageViews"`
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
	Timestamp int64  `json:"timestamp"`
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
