<#
#.SYNOPSIS
#    Audits a Google Takeout photos folder to check if each image has a corresponding JSON metadata file.
#.DESCRIPTION
#    This script recursively scans a folder for media files and checks if a corresponding JSON sidecar exists.
#    It implements the same filename derivation rules used by the Go tool's `deriveMetadataJsonPath` function:
#      - Strip trailing `-edited` when looking up the sidecar
#      - Detect a duplicate marker like `(1)` at the end of the base name and move it to the end of the sidecar
#      - Build `<name><ext>.supplemental-metadata`, truncate to the Takeout limit, append duplicate marker and `.json`
#.PARAMETER FolderPath
#    Path to the root Google Takeout Photos folder to audit.
#.PARAMETER OutFile
#    Path to write unmatched media file paths (default: `UnaccountedImages.txt` in the current directory).
#.PARAMETER Verbose
#    Emit additional diagnostic output during the scan.
#.EXAMPLE
#    .\Test-TakeoutPhotosMatches.ps1 -FolderPath "C:\Takeout\" -OutFile Unmatched.txt -Verbose
#    Audits the folder and writes unmatched file paths to `Unmatched.txt`.
#>

[CmdletBinding()]
param (
    # The path to the folder containing the Google Takeout photos and JSON metadata files
    [Parameter(Mandatory = $true)]
    [ValidateScript({ Test-Path $_ -PathType Container })]
    [string] $FolderPath,

    # Output file for unmatched paths
    [string] $OutFile = "UnaccountedImages.txt"
)

# Collect all JSON files (excluding the metadata.json files which are for albums, not individual photos)
$Jsons = Get-ChildItem -Path $FolderPath -Recurse -Filter "*.json" -File | Where-Object { $_.Name -ne 'metadata.json' }

# Build a case-insensitive set of JSON filenames for fast lookup
$JsonLookup = [System.Collections.Generic.HashSet[string]]::new([System.StringComparer]::OrdinalIgnoreCase)
foreach ($j in $Jsons) { $null = $JsonLookup.Add($j.Name) }

# Collect media files (exclude JSON files)
$Images = Get-ChildItem -Path $FolderPath -Recurse -File | Where-Object { $_.Extension -ne ".json" }

$Total = $Images.Count
$Count = 0

Write-Host "Auditing $($Images.Count) media files against $($Jsons.Count) JSON files..."

$Results = foreach ($Img in $Images) {

    # Update the progress
    $Count++
    if ($Count % 100 -eq 0) {
        Write-Progress -Activity "Auditing Takeout Photos" -Status "Processed $Count of $Total" -PercentComplete (($Count / $Total) * 100)
    }

    $MatchFound = $false
    $MatchType = "Unaccounted"
    $imgName = $Img.Name

    # Derive expected JSON filename using the same logic as deriveMetadataJsonPath
    $ext = $Img.Extension
    $name = $Img.BaseName
    $duplicateMarker = ""

    # Detect a trailing duplicate marker like (1) (this mimics the Go logic which checks the last 3 chars)
    if ($name.Length -gt 3) {
        $idx = $name.Length - 3
        if ($idx -gt 1 -and $name[$idx] -eq '(' -and $name[$name.Length - 1] -eq ')' -and $name[$idx - 1] -ne ' ') {
            $duplicateMarker = $name.Substring($idx)
            $name = $name.Substring(0, $idx)
        }
    }

    # Remove a trailing "-edited" suffix
    if ($name.Length -gt 7 -and $name.Substring($name.Length - 7) -eq "-edited") {
        $name = $name.Substring(0, $name.Length - 7)
    }

    $jsonName = $name + $ext + ".supplemental-metadata"

    # Truncation rule: Takeout limits the sidecar length; the Go code truncates to 51 chars total including ".json"
    $lenReduction = 5 # length of ".json"
    $maxBaseLen = 51 - $lenReduction
    if ($jsonName.Length -gt $maxBaseLen) {
        $jsonName = $jsonName.Substring(0, $maxBaseLen)
    }
    $jsonName = $jsonName + $duplicateMarker + ".json"

    if ($Verbose) { Write-Host "Checking: $imgName -> $jsonName" }

    if ($JsonLookup.Contains($jsonName)) {
        $MatchFound = $true
        $MatchType = if ($Img.Name -match "-edited") { "Edited" } else { "Direct" }
    } else {
        # Also try a direct un-truncated candidate just in case
        $direct = $name + $ext + ".supplemental-metadata.json"
        if ($JsonLookup.Contains($direct)) {
            $MatchFound = $true
            $MatchType = if ($Img.Name -match "-edited") { "Edited" } else { "Direct" }
        }
    }

    # No fuzzy fallback: matching is strict and follows the derived sidecar filename rules.

    [PSCustomObject]@{
        FileName = $imgName
        Matched  = $MatchFound
        Type     = $MatchType
        Path     = $Img.FullName
    }
}

Write-Progress -Activity "Auditing Takeout Photos" -Completed

# Summary
$Results | Group-Object Type | Select-Object Count, Name | Sort-Object Count -Descending | Format-Table -AutoSize

# Export unmatched
$Unaccounted = $Results | Where-Object { -not $_.Matched }
if ($Unaccounted) {
    $Unaccounted.Path | Out-File -FilePath $OutFile -Encoding UTF8
    Write-Host "`nFound $($Unaccounted.Count) unaccounted files. See $OutFile" -ForegroundColor Yellow
} else {
    Write-Host "`nSuccess! All files accounted for!" -ForegroundColor Green
}
