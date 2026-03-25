package photos

import (
	"strings"
	"testing"
	"time"
)

func Test_buildExifArgs(t *testing.T) {
	metadata := ImageMetadata{
		Title:          "Test Photo",
		Description:    "This is a test photo.",
		PhotoTakenTime: Timestamp{Timestamp: 1629037800}, // 2021-08-15 14:30:00 UTC
		CreationTime:   Timestamp{Timestamp: 1629037800}, // 2021-08-15 14:30:00 UTC
		GeoDataExif:    GeoData{Latitude: 37.7749, Longitude: -122.4194, Altitude: 10},
		People:         []People{{Name: "Alice"}, {Name: "Bob"}},
	}
	existing := ExistingTags{
		Title:            "",
		Description:      "",
		DateTimeOriginal: "0000:00:00 00:00:00",
		CreateDate:       "0000:00:00 00:00:00",
		GPSLatitude:      0,
		GPSLongitude:     0,
		GPSAltitude:      0,
		PersonInImage:    []string{},
	}
	want := []string{
		"-Title=Test Photo",
		"-Description=This is a test photo.",
		"-GPSLatitude=37.774900",
		"-GPSLongitude=-122.419400",
		"-GPSAltitude=10.000000",
		"-GPSLatitudeRef=N",
		"-GPSLongitudeRef=W",
		"-PersonInImage=Alice",
		"-PersonInImage=Bob",
		"-DateTimeOriginal=2021:08:15 14:30:00",
		"-CreateDate=2021:08:15 14:30:00",
		"-GPSTimeStamp=14:30:00",
		"-GPSDateStamp=2021:08:15",
	}
	got := buildExifArgs("photo.jpg", metadata, existing)
	if len(got) != len(want) || strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("buildExifArgs() = %v, want %v", got, want)
	}
}

func Test_buildExifArgs_noChanges(t *testing.T) {
	metadata := ImageMetadata{
		Title:          "Test Photo",
		Description:    "This is a test photo.",
		PhotoTakenTime: Timestamp{Timestamp: 1629037800}, // 2021-08-15 14:30:00 UTC
		CreationTime:   Timestamp{Timestamp: 1629037800}, // 2021-08-15 14:30:00 UTC
		GeoDataExif:    GeoData{Latitude: 37.7749, Longitude: -122.4194, Altitude: 10},
		People:         []People{{Name: "Alice"}, {Name: "Bob"}},
	}
	existing := ExistingTags{
		Title:            "Test Photo",
		Description:      "This is a test photo.",
		DateTimeOriginal: "2021:08:15 14:30:00",
		CreateDate:       "2021:08:15 14:30:00",
		GPSLatitude:      37.7749,
		GPSLongitude:     -122.4194,
		GPSAltitude:      10,
		GPSTimeStamp:     "14:30:00",
		GPSDateStamp:     "2021:08:15",
		GPSLatitudeRef:   "N",
		GPSLongitudeRef:  "W",
		PersonInImage:    []string{"Alice", "Bob"},
	}
	want := []string{}
	got := buildExifArgs("photo.jpg", metadata, existing)
	if len(got) != len(want) || strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("buildExifArgs() = %v, want %v", got, want)
	}
}

func Test_buildExifArgs_partialChanges(t *testing.T) {
	metadata := ImageMetadata{
		Title:          "Test Photo",
		Description:    "This is a test photo.",
		PhotoTakenTime: Timestamp{Timestamp: 1629037800}, // 2021-08-15 14:30:00 UTC
		CreationTime:   Timestamp{Timestamp: 1629037800}, // 2021-08-15 14:30:00 UTC
		GeoDataExif:    GeoData{Latitude: 37.7749, Longitude: -122.4194, Altitude: 10},
		People:         []People{{Name: "Alice"}, {Name: "Bob"}},
	}
	existing := ExistingTags{
		Title:            "Test Photo",
		Description:      "",
		DateTimeOriginal: "0000:00:00 00:00:00",
		CreateDate:       "2021:08:15 14:30:00",
		GPSLatitude:      0,
		GPSLongitude:     0,
		GPSAltitude:      0,
		PersonInImage:    []string{"Alice"},
	}
	want := []string{
		"-Description=This is a test photo.",
		"-GPSLatitude=37.774900",
		"-GPSLongitude=-122.419400",
		"-GPSAltitude=10.000000",
		"-GPSLatitudeRef=N",
		"-GPSLongitudeRef=W",
		"-PersonInImage=Bob",
		"-DateTimeOriginal=2021:08:15 14:30:00",
		"-GPSTimeStamp=14:30:00",
		"-GPSDateStamp=2021:08:15",
	}
	got := buildExifArgs("photo.jpg", metadata, existing)
	if len(got) != len(want) || strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("buildExifArgs() = %v, want %v", got, want)
	}
}

func Test_buildExifArgs_Video(t *testing.T) {
	metadata := ImageMetadata{
		Title:          "Test Video",
		Description:    "This is a test video.",
		PhotoTakenTime: Timestamp{Timestamp: 1629037800}, // 2021-08-15 14:30:00 UTC
		GeoDataExif:    GeoData{Latitude: 37.7749, Longitude: -122.4194, Altitude: 10},
	}
	existing := ExistingTags{
		Title:       "",
		Description: "",
		CreateDate:  "0000:00:00 00:00:00",
		GPSLatitude: 0,
	}
	want := []string{
		"-Title=Test Video",
		"-Description=This is a test video.",
		"-GPSLatitude=37.774900",
		"-GPSLongitude=-122.419400",
		"-GPSAltitude=10.000000",
		"-GPSLatitudeRef=N",
		"-GPSLongitudeRef=W",
		"-CreateDate=2021:08:15 14:30:00",
		"-ModifyDate=2021:08:15 14:30:00",
	}
	got := buildExifArgs("video.mp4", metadata, existing)
	if len(got) != len(want) || strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("buildExifArgs_Video() = %v, want %v", got, want)
	}
}

func Test_latRef(t *testing.T) {
	tests := []struct {
		name     string
		latitude float64
		want     string
	}{
		{"positive latitude", 37.7749, "N"},
		{"negative latitude", -37.7749, "S"},
		{"zero latitude", 0.0, "N"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := latRef(tt.latitude); got != tt.want {
				t.Errorf("latRef() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_lonRef(t *testing.T) {
	tests := []struct {
		name      string
		longitude float64
		want      string
	}{
		{"positive longitude", 122.4194, "E"},
		{"negative longitude", -122.4194, "W"},
		{"zero longitude", 0.0, "E"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lonRef(tt.longitude); got != tt.want {
				t.Errorf("lonRef() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_isUnsetDate(t *testing.T) {
	tests := []struct {
		name    string
		dateStr string
		want    bool
	}{
		{"empty string", "", true},
		{"zero date", "0000:00:00 00:00:00", true},
		{"epoch date", "1970:01:01 00:00:00", true},
		{"date with time", "1970:01:01 12:00:00", true},
		{"valid date", "2021:08:15 14:30:00", false},
		{"now", time.Now().Format("2006:01:02 15:04:05"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isUnsetDate(tt.dateStr); got != tt.want {
				t.Errorf("isUnsetDate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_isUnsetTime(t *testing.T) {
	tests := []struct {
		name    string
		timeStr string
		want    bool
	}{
		{"empty string", "", true},
		{"zero time", "00:00:00", true},
		{"invalid time", "0000:00:00", true},
		{"valid time", "12:30:45", false},
		{"now", time.Now().Format("15:04:05"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isUnsetTime(tt.timeStr); got != tt.want {
				t.Errorf("isUnsetTime() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_sanitizeExifString(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"string with null byte", "Hello\x00World", "HelloWorld"},
		{"string with multiple null bytes", "Hello\x00\x00World", "HelloWorld"},
		{"string without null bytes", "Hello World", "Hello World"},
		{"empty string", "", ""},
		{"string with newlines", "Hello\nWorld!", "HelloWorld!"},
		{"string with trailing whitespace", "  Hello World!  ", "Hello World!"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sanitizeExifString(tt.input); got != tt.want {
				t.Errorf("sanitizeExifString() = %v, want %v", got, tt.want)
			}
		})
	}
}
