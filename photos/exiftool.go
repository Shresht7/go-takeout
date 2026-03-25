package photos

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"time"
)

// Verifies that exiftool is installed and available in the system's PATH.
func exifToolExists() error {
	_, err := exec.LookPath("exiftool")
	if err != nil {
		return fmt.Errorf("exiftool not found in PATH: %w", err)
	}
	return nil
}

// Holds the fields we care about reading back
type ExistingTags struct {
	Title            string  `json:"Title"`
	Description      string  `json:"Description"`
	DateTimeOriginal string  `json:"DateTimeOriginal"`
	CreateDate       string  `json:"CreateDate"`
	GPSLatitude      float64 `json:"GPSLatitude"`
	GPSLongitude     float64 `json:"GPSLongitude"`
	GPSAltitude      float64 `json:"GPSAltitude"`
	GPSTimeStamp     string  `json:"GPSTimeStamp"`
	GPSDateStamp     string  `json:"GPSDateStamp"`
	GPSLatitudeRef   string  `json:"GPSLatitudeRef"`
	GPSLongitudeRef  string  `json:"GPSLongitudeRef"`
}

// Read existing EXIF tags from the media file at the specified path using exiftool and return them as an ExistingTags struct.
func readExistingTags(path string) (ExistingTags, error) {
	out, err := exec.Command("exiftool", "-json", "-Title", "-Description", "-DateTimeOriginal", "-CreateDate", "-GPSLatitude", "-GPSLongitude", "-GPSAltitude", "-GPSTimeStamp", "-GPSDateStamp", "-GPSLatitudeRef", "-GPSLongitudeRef", path).Output()
	if err != nil {
		return ExistingTags{}, fmt.Errorf("error running exiftool: %w", err)
	}
	var tags []ExistingTags
	if err := json.Unmarshal(out, &tags); err != nil {
		return ExistingTags{}, fmt.Errorf("error unmarshaling exiftool output: %w", err)
	}
	if len(tags) == 0 {
		return ExistingTags{}, fmt.Errorf("no tags found in exiftool output")
	}
	// Output is a list of files, but we only queried for one file, so we take the first element
	return tags[0], nil
}

func buildExifArgs(metadata ImageMetadata) []string {
	var args []string

	// Taken Timestamp: use `photoTakenTime.timestamp` if available
	if metadata.PhotoTakenTime.Timestamp != 0 {
		t := time.Unix(metadata.PhotoTakenTime.Timestamp, 0).UTC()
		// -if `(not $DateTimeOriginal) or ($DateTimeOriginal eq "0000:00:00 00:00:00") or ($DateTimeOriginal gt "1970:01:01 00:00:00")`
		args = append(args, "-if", `(not $DateTimeOriginal) or ($DateTimeOriginal eq "0000:00:00 00:00:00") or ($DateTimeOriginal gt "1970:01:01 00:00:00")`)
		// -DateTimeOriginal="2020:01:01 12:00:00"
		args = append(args, fmt.Sprintf("-DateTimeOriginal=%s", t.Format("2006:01:02 15:04:05")))
	}

	// Creation Timestamp: use `creationTime.timestamp` if available
	if metadata.CreationTime.Timestamp != 0 {
		t := time.Unix(metadata.CreationTime.Timestamp, 0).UTC()
		args = append(args, "-if", `(not $CreateDate) or ($CreateDate eq "0000:00:00 00:00:00") or ($CreateDate gt "1970:01:01 00:00:00")`)
		args = append(args, fmt.Sprintf("-CreateDate=%s", t.Format("2006:01:02 15:04:05")))
	}

	// Geolocation: use `geoDataExif` or `geoData`'s `latitude` and `longitude` if available, Prefer `geoDataExif` (raw from device) over `geoData` (google-adjusted) if both are available
	geo := metadata.GeoDataExif
	if geo.IsZero() {
		geo = metadata.GeoData
	}
	if !geo.IsZero() {
		// Add GPSLatitude, GPSLongitude, and GPSAltitude if they are not already set or are zero
		args = append(args, "-if", `(not $GPSLatitude) or ($GPSLatitude eq 0)`)
		args = append(args, fmt.Sprintf("-GPSLatitude=%f", geo.Latitude))
		args = append(args, "-if", `(not $GPSLongitude) or ($GPSLongitude eq 0)`)
		args = append(args, fmt.Sprintf("-GPSLongitude=%f", geo.Longitude))
		args = append(args, "-if", `(not $GPSAltitude) or ($GPSAltitude eq 0)`)
		args = append(args, fmt.Sprintf("-GPSAltitude=%f", geo.Altitude))
		// Add GPSTimeStamp and GPSDateTime based on the taken timestamp if available
		args = append(args, "-if", `(not $GPSTimeStamp) or ($GPSTimeStamp eq "00:00:00")`)
		args = append(args, fmt.Sprintf("-GPSTimeStamp=%s", time.Unix(metadata.PhotoTakenTime.Timestamp, 0).UTC().Format("15:04:05")))
		args = append(args, "-if", `(not $GPSDateStamp) or ($GPSDateStamp eq "0000:00:00")`)
		args = append(args, fmt.Sprintf("-GPSDateStamp=%s", time.Unix(metadata.PhotoTakenTime.Timestamp, 0).UTC().Format("2006:01:02")))
		// Add GPSLatitudeRef and GPSLongitudeRef based on the sign of latitude and longitude
		args = append(args, "-if", `(not $GPSLatitudeRef) or ($GPSLatitudeRef eq "")`)
		args = append(args, fmt.Sprintf("-GPSLatitudeRef=%s", latRef(geo.Latitude)))
		args = append(args, "-if", `(not $GPSLongitudeRef) or ($GPSLongitudeRef eq "")`)
		args = append(args, fmt.Sprintf("-GPSLongitudeRef=%s", lonRef(geo.Longitude)))
	}

	return args
}

// runExifTool executes the exiftool command with the specified arguments to update the metadata of the media file at destPath.
func runExifTool(destPath string, tagArgs []string) error {
	args := append([]string{"-overwrite_original"}, tagArgs...)
	args = append(args, destPath)

	cmd := exec.Command("exiftool", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("exiftool error: %v, output: %s", err, string(output))
	}
	return nil
}

func latRef(latitude float64) string {
	if latitude >= 0 {
		return "N"
	}
	return "S"
}

func lonRef(longitude float64) string {
	if longitude >= 0 {
		return "E"
	}
	return "W"
}
