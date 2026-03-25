package photos

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Shresht7/go-takeout/helpers"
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
	Title            string      `json:"Title"`
	Description      string      `json:"Description"`
	DateTimeOriginal string      `json:"DateTimeOriginal"`
	CreateDate       string      `json:"CreateDate"`
	GPSLatitude      float64     `json:"GPSLatitude"`
	GPSLongitude     float64     `json:"GPSLongitude"`
	GPSAltitude      float64     `json:"GPSAltitude"`
	GPSTimeStamp     string      `json:"GPSTimeStamp"`
	GPSDateStamp     string      `json:"GPSDateStamp"`
	GPSLatitudeRef   string      `json:"GPSLatitudeRef"`
	GPSLongitudeRef  string      `json:"GPSLongitudeRef"`
	PersonInImage    StringArray `json:"PersonInImage"`
}

func (e *ExistingTags) Get(tag string) string {
	switch tag {
	case "Title":
		return e.Title
	case "Description":
		return e.Description
	case "DateTimeOriginal":
		return e.DateTimeOriginal
	case "CreateDate":
		return e.CreateDate
	case "GPSTimeStamp":
		return e.GPSTimeStamp
	case "GPSDateStamp":
		return e.GPSDateStamp
	case "GPSLatitudeRef":
		return e.GPSLatitudeRef
	case "GPSLongitudeRef":
		return e.GPSLongitudeRef
	default:
		return ""
	}
}

// Read existing EXIF tags from the media file at the specified path using exiftool and return them as an ExistingTags struct.
func readExistingTags(path string) (ExistingTags, error) {
	out, err := exec.Command("exiftool", "-json",
		"-Title", "-Description",
		"-DateTimeOriginal", "-CreateDate",
		"-GPSLatitude#", "-GPSLongitude#", "-GPSAltitude#",
		"-GPSTimeStamp", "-GPSDateStamp",
		"-GPSLatitudeRef", "-GPSLongitudeRef",
		"-PersonInImage",
		path,
	).Output()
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

func buildExifArgs(path string, metadata ImageMetadata, existing ExistingTags) []string {
	var args []string

	// Title
	if existing.Title == "" && metadata.Title != "" {
		title := sanitizeExifString(metadata.Title)
		if title != "" {
			args = append(args, fmt.Sprintf("-Title=%s", title))
		}
	}

	// Description
	if existing.Description == "" && metadata.Description != "" {
		description := sanitizeExifString(metadata.Description)
		if description != "" {
			args = append(args, fmt.Sprintf("-Description=%s", description))
		}
	}

	// Geolocation: use `geoDataExif` or `geoData`'s `latitude` and `longitude` if available,
	// Prefer `geoDataExif` (raw from device) over `geoData` (google-adjusted) if both are available
	geo := metadata.GeoDataExif
	if geo.IsZero() {
		geo = metadata.GeoData
	}
	if !geo.IsZero() {
		// Add GPSLatitude, GPSLongitude, and GPSAltitude if they are not already set or are zero
		if existing.GPSLatitude == 0 {
			args = append(args, fmt.Sprintf("-GPSLatitude=%f", geo.Latitude))
		}
		if existing.GPSLongitude == 0 {
			args = append(args, fmt.Sprintf("-GPSLongitude=%f", geo.Longitude))
		}
		if existing.GPSAltitude == 0 {
			args = append(args, fmt.Sprintf("-GPSAltitude=%f", geo.Altitude))
		}

		// Add GPSLatitudeRef and GPSLongitudeRef based on the sign of latitude and longitude
		if existing.GPSLatitudeRef == "" {
			args = append(args, fmt.Sprintf("-GPSLatitudeRef=%s", latRef(geo.Latitude)))
		}
		if existing.GPSLongitudeRef == "" {
			args = append(args, fmt.Sprintf("-GPSLongitudeRef=%s", lonRef(geo.Longitude)))
		}
	}

	// People: add `PersonInImage` entries if not already present
	if len(metadata.People) > 0 {
		existingPeople := []string{}
		for _, person := range existing.PersonInImage {
			existingPeople = append(existingPeople, strings.ToLower(person))
		}

		for _, person := range metadata.People {
			name := sanitizeExifString(person.Name)
			if name == "" {
				continue
			}
			if !helpers.Contains(existingPeople, name) {
				args = append(args, fmt.Sprintf("-PersonInImage=%s", name))
			}
		}
	}

	// Handle Timestamps (Images vs Videos)
	ext := filepath.Ext(path)
	if isVideo(ext) {
		// Video Timestamps: QuickTime standard expects UTC for CreateDate and ModifyDate
		if isUnsetDate(existing.CreateDate) && metadata.PhotoTakenTime.Timestamp > 0 {
			timestamp := time.Unix(metadata.PhotoTakenTime.Timestamp, 0).UTC()
			args = append(args, fmt.Sprintf("-CreateDate=%s", timestamp.Format("2006:01:02 15:04:05")))
			args = append(args, fmt.Sprintf("-ModifyDate=%s", timestamp.Format("2006:01:02 15:04:05")))
		}
	} else {
		// Image Timestamps
		if isUnsetDate(existing.DateTimeOriginal) && metadata.PhotoTakenTime.Timestamp > 0 {
			timestamp := time.Unix(metadata.PhotoTakenTime.Timestamp, 0).UTC()
			args = append(args, fmt.Sprintf("-DateTimeOriginal=%s", timestamp.Format("2006:01:02 15:04:05")))
		}
		if isUnsetDate(existing.CreateDate) && metadata.CreationTime.Timestamp > 0 {
			timestamp := time.Unix(metadata.CreationTime.Timestamp, 0).UTC()
			args = append(args, fmt.Sprintf("-CreateDate=%s", timestamp.Format("2006:01:02 15:04:05")))
		}

		// Add GPS specific time tags for images
		if !geo.IsZero() {
			if isUnsetTime(existing.GPSTimeStamp) && metadata.PhotoTakenTime.Timestamp > 0 {
				timestamp := time.Unix(metadata.PhotoTakenTime.Timestamp, 0).UTC()
				args = append(args, fmt.Sprintf("-GPSTimeStamp=%s", timestamp.Format("15:04:05")))
			}
			if isUnsetDate(existing.GPSDateStamp) && metadata.PhotoTakenTime.Timestamp > 0 {
				timestamp := time.Unix(metadata.PhotoTakenTime.Timestamp, 0).UTC()
				args = append(args, fmt.Sprintf("-GPSDateStamp=%s", timestamp.Format("2006:01:02")))
			}
		}
	}

	return args
}

// runExifTool executes the exiftool command with the specified arguments to update the metadata of the media file at destPath.
func runExifTool(destPath string, tagArgs []string) error {
	ext := filepath.Ext(destPath)
	args := []string{"-overwrite_original"}

	// Use QuickTimeUTC for videos to ensure correct timezone handling
	if isVideo(ext) {
		args = append(args, "-api", "QuickTimeUTC")
	}

	args = append(args, tagArgs...)
	args = append(args, destPath)

	cmd := exec.Command("exiftool", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("exiftool error: %v, output: %s", err, string(output))
	}
	return nil
}

// -------
// HELPERS
// -------

// Return the appropriate latitude reference (N/S) based on the sign of the latitude value
func latRef(latitude float64) string {
	if latitude >= 0 {
		return "N"
	}
	return "S"
}

// Return the appropriate longitude reference (E/W) based on the sign of the longitude value
func lonRef(longitude float64) string {
	if longitude >= 0 {
		return "E"
	}
	return "W"
}

// isUnsetDate checks if a date string is empty or represents an unset/zero date (e.g., "0000:00:00 00:00:00" or "1970:01:01 00:00:00")
func isUnsetDate(dateStr string) bool {
	return dateStr == "" || dateStr == "0000:00:00 00:00:00" || dateStr == "1970:01:01 00:00:00" || strings.HasPrefix(dateStr, "1970:01:01")
}

// isUnsetTime checks if a time string is empty or represents an unset/zero time (e.g., "00:00:00")
func isUnsetTime(timeStr string) bool {
	return timeStr == "" || timeStr == "00:00:00" || timeStr == "0000:00:00"
}

// sanitizeExifString cleans a string to ensure it is safe for use as an EXIF tag value
// by removing or replacing characters that could cause issues with exiftool or the underlying file system. This includes trimming whitespace, replacing newlines with spaces, and removing any embedded NUL characters.
func sanitizeExifString(s string) string {
	if s == "" {
		return s
	}

	// Replace newlines and carriage returns with spaces
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\r\n", "")

	// Replace any embedded NULs
	s = strings.ReplaceAll(s, "\x00", "")

	// Trim any leading/trailing whitespaces
	s = strings.TrimSpace(s)

	return s
}

// StringArray unmarshals either a single JSON string or an array of JSON strings
type StringArray []string

func (s *StringArray) UnmarshalJSON(bytes []byte) error {
	// Try unmarshaling as a single string
	var single string
	if err := json.Unmarshal(bytes, &single); err == nil {
		*s = StringArray{single}
		return nil
	}

	// Try unmarshaling as an array of strings
	var array []string
	if err := json.Unmarshal(bytes, &array); err == nil {
		*s = StringArray(array)
		return nil
	}

	// If value is null or empty, leave nil/empty
	var empty interface{}
	if err := json.Unmarshal(bytes, &empty); err == nil {
		*s = nil
		return nil
	}

	return fmt.Errorf("invalid JSON for StringArray: %s", string(bytes))
}
