<#
.SYNOPSIS
    Extracts all unique JSON paths from the JSON files in a specified folder.
.DESCRIPTION
    This script recursively searches through a specified folder for JSON files (default filter is "*.json"),
    parses them, and extracts all unique JSON paths in dot notation.
.PARAMETER FolderPath
    The path to the folder containing the JSON files (e.g. the Google Takeout folder).
    This parameter is mandatory and must point to a valid directory.
.PARAMETER Filter
    The filter to apply when searching for JSON files. The default value is "*.json",
    You can change this filter if the JSON files have a different naming pattern.
.EXAMPLE
    Get-JsonPaths.ps1 -FolderPath "C:\Users\YourName\Downloads\Takeout\Google Photos"
    This command will search through the specified folder and all its subfolders for JSON files
    matching the default filter, extract all unique JSON paths, and output them to the console.
.EXAMPLE
    Get-JsonPaths.ps1 -FolderPath "C:\Users\YourName\Downloads\Takeout\Google Photos" -Filter "metadata.json"
    This command will search for all metadata JSON files in the specified folder and extract unique JSON paths from them.
#>

Param (
    # The path to the folder containing the JSON files (e.g. the Google Takeout folder)
    [Parameter(Mandatory = $true)]
    [ValidateScript({ Test-Path $_ -PathType Container })]
    [string] $FolderPath,

    # The filter to apply when searching for JSON files (default is "*.json")
    [string] $Filter = "*.json",

    # The files or patterns to exclude when searching for JSON files
    [string[]] $Exclude = @()
)

# Helper function to recursively extract JSON paths from an object and its nested properties and arrays
function Get-JsonPaths($Object, $Prefix = "") {
    $Paths = @()
    if ($Object -is [PSCustomObject]) {
        foreach ($Property in $Object.PSObject.Properties) {
            $Path = if ($Prefix) { "$Prefix.$($Property.Name)" } else { $Property.Name }
            $Paths += $Path
            $Paths += Get-JsonPaths -Object $Property.Value -Prefix $Path
        }
    } elseif ($Object -is [Array]) {
        foreach ($Item in $Object) {
            $Paths += Get-JsonPaths -Object $Item -Prefix $Prefix
        }
    }
    return $Paths
}

# Recursively search for JSON files in the specified folder, parse them, and extract unique JSON paths
Get-ChildItem -Path $FolderPath -Recurse -Filter $Filter -Exclude $Exclude
| ForEach-Object {
    try {
        $Json = Get-Content -Path $_.FullName -Raw -Encoding UTF8 -ErrorAction SilentlyContinue | ConvertFrom-Json
        Get-JsonPaths -Object $Json
    }
    catch {
        Write-Warning "Failed to parse JSON file: $($_.FullName). Error: $_"
    }
} | Select-Object -Unique
