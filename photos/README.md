# Google Takeout Photos

Photos in the Google Takeout Photos export have some of their metadata scrubbed out of the image files, but this metadata is preserved in sidecar JSON files that accompany each photo. The `go-takeout photos` subcommand is designed to work with this structure to ensure that the metadata is properly reconciled with the photo files.

## Command Line Interface

The main functionality of the `photos` subcommand is to reconcile the photos data, which involves matching the photos metadata with the actual photo files and applying any necessary changes to ensure that the metadata is accurate and up-to-date. This is achieved through the `reconcile` (alias: `apply`, `process`) command, which processes the photos data and updates the metadata accordingly.

To ensure that the takeout data can be properly processed use the `scan` subcommand that generates a report of the takeout data and identifies any issues that may need to be addressed before reconciliation. If the scan is able to match every file with a metadata json file, then the reconciliation process should be straightforward. However, if there are unmatched files or metadata, you may need to manually review the scan report and address any issues before running the reconciliation process. By default, the `reconcile` command will only run if the scan report indicates that there are no issues, but you can override this behavior with the `--force` flag.

Use the `expect` subcommand to see what the tool expects the json metadata filename to be for a given photo file, which can be helpful for troubleshooting any unmatched files or metadata.

## Deduplication

The `dedupe` subcommand manages duplicate files in your library. By default, it finds identical files and replaces duplicates with **hard links**, which preserves the file in its original location while reclaiming disk space.

```bash
# Link duplicates (Default behavior)
go-takeout photos dedupe <directory>

# Preview what would happen without making changes
go-takeout photos dedupe <directory> --simulate

# Permanently delete duplicates instead of linking
go-takeout photos dedupe <directory> --delete
```

It uses a two-pass approach for maximum performance:
1. **Size Check**: Groups files by their exact byte size. Only files with identical sizes are considered duplicate candidates.
2. **BLAKE3 Hashing**: Calculates a high-performance BLAKE3 hash for all candidate files to confirm bit-for-bit identity.

## Video Support


### Folder

The Google Takeout export is typically a root folder called "Google Photos" containing:
- **Year Folders**: e.g. "Photos from 2023/" containing photos uploaded that year but **not** in a specific album.
- **Album Folders**: e.g. "Vacation 2023/" containing photos from that album. Note: Photos in multiple albums are duplicated in each album folder.
- **Sidecar Files**: Each media file (like `IMG_1234.jpg`) has a corresponding JSON file (like `IMG_1234.json.supplimental-metadata.json`)
- **metadata.json**: Contains metadata about the album

```tree
Google Photos/
├── Photos from 2023/
│   ├── IMG_1234.jpg
│   ├── IMG_1234.json.supplemental-metadata.json
│   └── ...
├── Vacation 2023/
│   ├── IMG_1234.jpg
│   ├── IMG_1234.json.supplemental-metadata.json
│   └── metadata.json
│   └── ...
```

### Pattern Matches

This tool implements the common heuristics used by Google Takeout to name sidecar JSON files. Important rules:

- Edited images: `IMAGENAME-edited.EXT` maps to the original sidecar `IMAGENAME.EXT.supplemental-metadata.json`.
- Duplicate copies: Google moves the duplicate marker to the end of the sidecar name. Example: `IMAGENAME(1).EXT` -> `IMAGENAME.EXT.supplemental-metadata(1).json`.
- The sidecar file includes the original file's extension in its name (e.g. `.jpg`), not `.json` in the middle of the name.
- Long filenames: if the constructed sidecar filename would be very long, Takeout truncates the name before adding the final `.json` extension (implementation-specific limits vary). This tool mirrors that truncation behavior so it finds the same sidecar files Takeout produced. In short: the tool builds `<name><ext>.supplemental-metadata`, truncates if necessary, then appends any duplicate marker and `.json`.

> [!NOTE]
> These heuristics cover the vast majority of exports but there may be edge cases requiring manual inspection.


### Image Metadata JSON

> [!TIP]
> To extract all possible keys from the JSON files, run the `Get-JsonPaths.ps1` script in the `scripts/` directory and point it to a takeout folder. This will output all unique JSON paths in dot notation, which can be used to understand the structure of the metadata.

The JSON files are crucial because Google strips out the metadata (like GPS and Date Taken) from the image itself during export. The JSON contains:
- `title`: The original filename
- `description`: Any captions or descriptions added in Google Photos
- `imageViews`: The number of times the photo has been viewed (presumably on Google Photos)
- `creationTime`:
  - `timestamp`: The original date and time the photo was created (in seconds since epoch)
  - `formatted`: A human-readable date string
- `photoTakenTime`:
  - `timestamp`: The original date and time the photo was taken (in seconds since epoch)
  - `formatted`: A human-readable date string
- `geoData`:
  - `latitude`: The latitude where the photo was taken
  - `longitude`: The longitude where the photo was taken
  - `altitude`: The altitude where the photo was taken
  - `latitudeSpan`: The latitude span of the photo
  - `longitudeSpan`: The longitude span of the photo
- `geoDataExif`:
  - `latitude`: The latitude from the EXIF data
  - `longitude`: The longitude from the EXIF data
  - `altitude`: The altitude from the EXIF data
  - `latitudeSpan`: The latitude span from the EXIF data
  - `longitudeSpan`: The longitude span from the EXIF data
- `url`: The URL to the photo on Google Photos
- `people`:
  - `name`: The name of the person tagged in the photo
- `googlePhotosOrigin`:
  - `mobileUpload`:
    - `deviceFolder`:
      - `localFolderName`: The name of the folder on the mobile device where the photo was uploaded from
    - `deviceType`: The type of device the photo was uploaded from (e.g. "ANDROID_PHONE", etc.)
  - `picasa`:
  - `photosDesktopUploader`:
  - `composition`:
    - `type`:
  - `driveSync`:
- `favorited`: Whether the photo was favorited in Google Photos
- `appSource`:
  - `androidPackageName`: The package name of the Android app that uploaded the photo

### Album Metadata JSON

> [!TIP]
> Use the `Get-JsonPaths.ps1` script with the `-Filter metadata.json` option to extract all unique JSON paths from the album metadata files.

The `metadata.json` file in each album folder contains:
- `title`: The name of the album
- `description`: The description of the album
- `access`:
- `date`:
  - `timestamp`: The date the album was created (in seconds since epoch)
  - `formatted`: A human-readable date string
- `enrichments`:
  - `narrativeEnrichment`:
    - `text`:
  - `locationEnrichment`:
    - `location`:
      - `name`:
      - `description`:
      - `latitudeE7`:
      - `longitudeE7`:
  - `mapEnrichment`:
    - `origin`:
      - `name`:
      - `description`:
      - `latitudeE7`:
      - `longitudeE7`:
    - `destination`:
      - `name`:
      - `description`:
      - `latitudeE7`:
      - `longitudeE7`:

---

## Reference

- https://github.com/m1rkwood/google-photos-takeout-scripts
