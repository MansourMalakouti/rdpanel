$ErrorActionPreference = "Stop"
$RepoWin = Split-Path -Parent $PSScriptRoot
$Drive = $RepoWin.Substring(0, 1).ToLowerInvariant()
$Rest = $RepoWin.Substring(2).Replace('\', '/')
$RepoWsl = "/mnt/$Drive$Rest"
wsl -e bash -lc "bash '$RepoWsl/scripts/ci-local.sh'"
exit $LASTEXITCODE
