<#
.SYNOPSIS
    Audits a Google Takeout photos folder to check if each image has a corresponding JSON metadata file.
.DESCRIPTION
    This script recursively scans a specified folder for image files and checks if there is a corresponding JSON
    metadata file for each image. It accounts for common naming patterns used by Google Takeout, including:
    - Direct matches (Name.jpg -> Name.jpg.supplemental-metadata.json)
    - Edited versions (Name-edited.jpg -> Name.jpg.supplemental-metadata.json)
    - Duplicates (Name(1).jpg -> Name.jpg.supplemental-metadata(1).json)
    - Truncated names (if the image name exceeds Google's truncation limit)
.PARAMETER FolderPath
    The path to the folder containing the Google Takeout photos and JSON metadata files.
.EXAMPLE
    .\Test-TakeoutPhotosMatches.ps1 -FolderPath "C:\Takeout\"
    Audits the "C:\Takeout\" folder for photo metadata matches and outputs a summary of results.
#>

[CmdletBinding()]
param (
    # The path to the folder containing the Google Takeout photos and JSON metadata files
    [Parameter(Mandatory = $true)]
    [ValidateScript({ Test-Path $_ -PathType Container })]
    [string] $FolderPath
)

# Collect all JSON files (excluding the metadata.json files which are for albums, not individual photos)
$Jsons = Get-ChildItem -Path $FolderPath -Recurse -Filter "*.json" -Exclude "metadata.json" -File
$Suffix = ".supplemental-metadata"

# Use a HashSet of Name for fast lookups
$JsonLookup = [System.Collections.Generic.HashSet[string]]::new([System.StringComparer]::OrdinalIgnoreCase)
foreach ($j in $Jsons) { $null = $JsonLookup.Add($j.Name) }

$Images = Get-ChildItem -Path $FolderPath -Recurse -Exclude "*.json" -File

$Total = $Images.Count
$Count = 0

Write-Host "Auditing $($Images.Count) images against $($Jsons.Count) JSON files..."

$Results = foreach ($Img in $Images) {

    # Update the progress
    $Count++
    if ($Count % 100 -eq 0) {
        Write-Progress -Activity "Auditing Takeout Photos" -Status "Processed $Count of $Total" -PercentComplete (($Count / $Total) * 100)
    }

    $MatchFound = $false
    $MatchType = "Unaccounted"
    $ImgName = $Img.Name
    
    # Generate candidate JSON names based on known patterns
    $Candidates = @($ImgName)

    # Strip "-edited" (anywhere in the name)
    if ($ImgName -match "-edited") {
        $Candidates += ($ImgName -replace "-edited", "")
    }

    # Try every name in our candidate list
    foreach ($Name in ($Candidates | Select-Object -Unique)) {
        if ($MatchFound) { break }

        # Direct Match
        # Name.jpg -> Name.jpg.supplemental-metadata.json
        $DirectMatch = "$Name$Suffix.json"
        
        # Duplicate Match (Google's way of handling duplicates)
        # Name(1).jpg -> Name.jpg.supplemental-metadata(1).json
        $DuplicateMatch = if ($Name -match "^(.+)(\(\d+\))(\.[^.]+)$") {
            $matches[1] + $matches[3] + $Suffix + $matches[2] + ".json"
        } else { $null }

        $Possibilities = @($DirectMatch, $DuplicateMatch)        
        foreach ($P in $Possibilities) {
            if ($P -and $JsonLookup.Contains($P)) {
                $MatchFound = $true
                $MatchType = if ($ImgName -match "-edited") { "Edited" } else { "Direct" }
                break
            }
        }
    }

    # Final Fallback: Truncated names (if no match found yet)
    if (-not $MatchFound) {
        # Google's truncation limit is ~51 chars including .json
        # We check if any JSON starts with a significant part of the original image name
        $Root = $Img.BaseName -replace "-edited|\(\d+\)| - \d+", ""
        if ($Root.Length -gt 10) {
            $Fuzzy = $Jsons | Where-Object { $_.BaseName.StartsWith($Root) -and $_.BaseName.Length -gt 25 }
            if ($Fuzzy) {
                $MatchFound = $true
                $MatchType = "Truncated"
            }
        }
    }

    [PSCustomObject]@{
        FileName = $ImgName
        Matched  = $MatchFound
        Type     = $MatchType
        Path     = $Img.FullName
    }
}

Write-Progress -Activity "Auditing Takeout Photos" -Completed

# Summary of results
$Results | Group-Object Type | Select-Object Count, Name | Sort-Object Count -Descending

# Export Unaccounted for debugging
$Unaccounted = $Results | Where-Object { -not $_.Matched }
if ($Unaccounted) {
    $Unaccounted.Path | Out-File -FilePath "UnaccountedImages.txt" -Encoding UTF8
    Write-Host "`nFound $($Unaccounted.Count) unaccounted files. See UnaccountedImages.txt" -ForegroundColor Yellow
} else {
    Write-Host "`nSuccess! All files accounted for!" -ForegroundColor Green
}
