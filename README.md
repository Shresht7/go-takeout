# `go-takeout`

Command-line utilities to help users manage and process their Google Takeout data more effectively.

## Photos

The `go-takeout photos` subcommand is responsible for processing the Google Takeout photos data.

The main functionality of the `photos` subcommand is to reconcile the photos data, which involves matching the photos metadata with the actual photo files and applying any necessary changes to ensure that the metadata is accurate and up-to-date. This is achieved through the `reconcile` (alias: `apply`, `process`) command, which processes the photos data and updates the metadata accordingly.

To ensure that the takeout data can be properly processed use the `scan` subcommand that generates a report of the takeout data and identifies any issues that may need to be addressed before reconciliation. If the scan is able to match every file with a metadata json file, then the reconciliation process should be straightforward. However, if there are unmatched files or metadata, you may need to manually review the scan report and address any issues before running the reconciliation process. By default, the `reconcile` command will only run if the scan report indicates that there are no issues, but you can override this behavior with the `--force` flag.
Use the `expect` subcommand to see what the tool expects the json metadata filename to be for a given photo file, which can be helpful for troubleshooting any unmatched files or metadata.

## Deduplication

Google Takeout often exports the same photo multiple times if it appears in multiple albums. The `dedupe` subcommand finds these bit-for-bit duplicates using the BLAKE3 hashing algorithm and can replace them with hard links to save disk space while keeping the photos visible in all their original folders.

```bash
go-takeout photos dedupe <directory> --link
```

## Performance

The `reconcile` command is designed for high performance and can process thousands of files quickly by utilizing a concurrent worker pool. By default, it uses all available CPU cores, but you can customize this with the `--workers` flag. A progress bar provides real-time feedback during the reconciliation process.

See `go-takeout photos --help` or the [photos documentation](./photos/README.md) for more details.

## Thanks and Attribution

Thanks to Google for providing the Google Takeout service, which allows users to export their data from various Google services. 

Thanks to exiftool for providing a powerful and flexible tool for reading and writing metadata in image files, which is used by this project to process the photos data.

---

## License

This project is licensed under the MIT License. See the [LICENSE](./LICENSE) file for more details.
