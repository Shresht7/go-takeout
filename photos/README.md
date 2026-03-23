# Google Takeout Photos

## Structure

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

> [!CAUTION]
> Multiple photos can match to the same JSON file. For example:
> - Edited versions of photos (e.g. `IMAGENAME-edited.EXTENSION`) still match to the original JSON file (e.g. `IMAGENAME.EXTENSION.supplemental-metadata.json`).
> - The paranthesis in the (duplicate) files is moved to the end, just before the final extension. For example, `IMAGENAME(1).EXTENSION` -> `IMAGENAME.EXTENSION.supplemental-metadata(1).json`.
> - If the filename is too long, it get's truncated in the JSON file starting with the "supplemental-metadata" part. For example, `IMAGE-WITH-VERY-LONG-FILENAME.EXTENSION` -> `IMAGE-WITH-VERY-LONG-FILENAME.EXTENSION.supple.json`. (The total seems to be 51 characters including the final extension). This can cut into the original filename if needed.
    
- `IMAGENAME.EXTENSION` -> `IMAGENAME.EXTENSION.supplemental-metadata.json`
- `IMAGENAME-edited.EXTENSION` -> `IMAGENAME.EXTENSION.supplemental-metadata.json`
- `IMAGENAME(1).EXTENSION` -> `IMAGENAME.EXTENSION.supplemental-metadata(1).json`
- `IMAGE-WITH-VERY-LONG-FILENAME.EXTENSION` -> `IMAGE-WITH-VERY-LONG-FILENAME.EXTENSION.supple.json`

> [!NOTE]
> Some manual intervention may still be required.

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
