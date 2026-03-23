[CmdletBinding()]
param (
    # The path to the folder containing the Google Takeout photos and metadata JSON files
    [Parameter(Mandatory = $true)]
    [ValidateScript({ Test-Path $_ -PathType Container })]
    [string] $FolderPath
)

$Images = Get-ChildItem -Path $FolderPath -Recurse -Exclude "*.json" -File
$Jsons = Get-ChildItem -Path $FolderPath -Recurse -Filter "*.json" -File | Where-Object { $_.Name -ne "metadata.json" } 
$JsonLookup = [System.Collections.Generic.HashSet[string]]::new([System.StringComparer]::OrdinalIgnoreCase)
foreach ($json in $Jsons) { $null = $JsonLookup.Add($json.Name) }

$Total = $Images.Count
$Count = 0

Write-Host "Found $($Images.Count) images and $($Jsons.Count) JSON files"

$Unaccounted = @()

$Results = foreach ($Img in $Images) {
    $Count++
    if ($Count % 50 -eq 0) { # Match every 50 images to avoid excessive progress updates
        Write-Progress -Activity "Matching Images to JSON" -Status "Processed $Count of $Total images" -PercentComplete (($Count / $Total) * 100)
    }

    $MatchFound = $false
    $MatchType = "Unaccounted"

    # Direct Match (image.ext.json)
    $DirectName = $Filter -replace "\*", "$($Img.Name)"
    if ($JsonLookup.Contains($DirectName)) { $MatchFound = $true; $MatchType = "Direct" }

    # Extension Swap Match (image.ext -> image.json)
    if (-not $MatchFound) {
        $BaseName = [System.IO.Path]::GetFileNameWithoutExtension($Img.Name)
        $ExtMatchName = $Filter -replace "\*", "$BaseName"
        if ($JsonLookup.Contains($ExtMatchName)) { $MatchFound = $true; $MatchType = "Extension Swap" }
    }

    # Edited Match (image-edited.ext -> image.json)
    $OriginalBase = $Img.Name -replace "-edited(?=\.[^\.]+$)", ""
    $OriginalJson = $Filter -replace "\*", "$($OriginalBase)"
    if (-not $MatchFound -and $JsonLookup.Contains($OriginalJson)) { $MatchFound = $true; $MatchType = "Edited" }

    # Duplicate Match
    if (-not $MatchFound -and $Img.Name -match "\(\d+\)\.[^.]+$") {
        $NameWithoutNumber = $Img.Name -replace "\(\d+\)(?=\.[^\.]+$)", "$1"
        $Number = [int]($Img.Name -replace ".*\((\d+)\)\.[^.]+$", '$1')
        $DuplicateName = $Filter -replace "\*", "$NameWithoutNumber"
        if ($JsonLookup.Contains($DuplicateName)) { $MatchFound = $true; $MatchType = "Duplicate" }
    }

    # Truncated Match (startsWith Name + .json)
    if (-not $MatchFound) {
        $ExpectedBase = $Img.Name + ".supplemental-metadata"
        $Match = $Jsons | Where-Object {
            $ExpectedBase.StartsWith($_.BaseName) -and $_.BaseName.Length -gt 25
        }

        if ($Match) { 
            $MatchFound = $true
            $MatchType = "Truncated"
        }
    }

    if (-not $MatchFound) {
        $Unaccounted += $Img.FullName
    }

    [PSCustomObject]@{
        ImagePath = $Img.FullName
        Type = $MatchType
        Matched = $MatchFound
    }
}

Write-Progress -Activity "Matching Images to JSON" -Completed

$Results | Group-Object Type | Select-Object Count, Name |  Sort-Object Count -Descending

$Unaccounted | Out-File -FilePath "UnaccountedImages.txt" -Encoding UTF8
