$ErrorActionPreference = "Stop"
$RepoWin = Split-Path -Parent $PSScriptRoot
wsl.exe -d Debian --cd "$RepoWin" --exec bash scripts/ci-local.sh
exit $LASTEXITCODE
