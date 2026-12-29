$projectRoot = Split-Path $PSScriptRoot -Parent
$gitHelpExe = Join-Path $projectRoot "githelp.exe"

function prompt {
    $currentPath = (Get-Location).Path
    $folderName = Split-Path $currentPath -Leaf

    $branch = & $gitHelpExe 2>$null

    if ($LASTEXITCODE -eq 0) {
        "$folderName($branch)> "
    }
    else {
        "$currentPath> "
    }
}
