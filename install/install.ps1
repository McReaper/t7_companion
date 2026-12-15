# Universal installer for t7kb on Windows — the BO3-modding knowledge search tool.
# Downloads the latest release (binary + embedding model) and the database into
# one directory; any MCP-capable agent (Claude Code, Codex, OpenCode, Copilot,
# Cursor) then points at "<dir>\t7kb.exe mcp". Re-runnable: it installs, updates
# an install that isn't the latest release, and leaves the latest alone; the
# ~0.9 GB database downloads again only when the release's differs. -Force
# reinstalls the latest release anyway. install.tests.ps1 beside it tests it
# offline.
#
#   irm https://raw.githubusercontent.com/McReaper/t7_companion/main/install/install.ps1 | iex
#   .\install.ps1 [-Target <dir>] [-Force]    # default target: %LOCALAPPDATA%\t7kb
param([string]$Target = "$env:LOCALAPPDATA\t7kb", [switch]$Force)

$ErrorActionPreference = "Stop"
$repo = "McReaper/t7_companion"
$base = "https://github.com/$repo/releases/latest/download"

$exe = Join-Path $Target "t7kb.exe"
$db = Join-Path $Target "t7kb.db"
$dbZip = Join-Path $Target "t7kb.db.zip"
# The release an install came from, written once it is in place.
$stamp = Join-Path $Target "release.txt"

# A release as GitHub's API describes it ("latest", or "tags/<tag>"), or $null
# when it can't say (offline, rate-limited).
function Get-ReleaseInfo([string]$which) {
    try { return Invoke-RestMethod "https://api.github.com/repos/$repo/releases/$which" } catch { return $null }
}

# The SHA-256 of a release's t7kb.db.zip, as GitHub lists it ("sha256:<hex>"),
# or $null when it doesn't.
function Get-DatabaseDigest($info) {
    if ($info) { return ($info.assets | Where-Object { $_.name -eq "t7kb.db.zip" }).digest }
}

# The version the install at $Target runs, without its "v", or $null when
# nothing says. An install from before the stamp asks its binary ("dev" for a
# build from source).
function Get-InstalledVersion {
    if (Test-Path $stamp) { return (Get-Content $stamp -Raw).Trim().TrimStart("v") }
    try {
        if ((& $exe --version 2>$null | Out-String) -match "version v?(\S+)") { return $Matches[1] }
    } catch {}
    return $null
}

# Return, not exit: piped into iex, exit would close the user's PowerShell.
$release = Get-ReleaseInfo "latest"
if (-not $Force -and (Test-Path $exe) -and ((Test-Path $db) -or (Test-Path $dbZip))) {
    if (-not $release) {
        Write-Host "t7kb is installed at $Target, and GitHub didn't say which release is the latest (offline or rate-limited): nothing changed. Run this again later, or pass -Force to reinstall."
        return
    }
    if ((Get-InstalledVersion) -eq "$($release.tag_name)".TrimStart("v")) {
        Write-Host "t7kb $($release.tag_name), the latest release, is already installed at $Target."
        return
    }
}

# curl.exe is a native command: a failed download sets $LASTEXITCODE, it doesn't throw.
# It writes to a .part, so a download cut short never passes for the file: a
# t7kb.db.zip in place is whole.
function Get-Release([string]$name, [string]$out) {
    Write-Host "  downloading $name ..."
    curl.exe -L --fail --progress-bar -o "$out.part" "$base/$name"
    if ($LASTEXITCODE -ne 0) {
        Remove-Item "$out.part" -Force -ErrorAction SilentlyContinue
        throw "downloading $name failed (curl exit $LASTEXITCODE)"
    }
    Move-Item "$out.part" $out -Force
}

$updating = Test-Path $db
New-Item -ItemType Directory -Force -Path $Target | Out-Null
$tmp = Join-Path $env:TEMP "t7kb_install.zip"

Write-Host "Installing t7kb to $Target"
Get-Release "t7kb_windows_amd64.zip" $tmp

# Each open agent session runs this t7kb.exe as its MCP server, which holds the
# exe and t7kb.db open, and Windows can't replace an open file: stop them.
# Each session starts the new one when it restarts.
Get-Process t7kb -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $exe } |
    Stop-Process -Force -PassThru | Wait-Process -Timeout 10 -ErrorAction SilentlyContinue

$stage = Join-Path $env:TEMP "t7kb_install"
Remove-Item $stage -Recurse -Force -ErrorAction SilentlyContinue
Expand-Archive -Path $tmp -DestinationPath $stage -Force
Remove-Item $tmp -Force
Get-ChildItem $stage -Recurse -File | ForEach-Object {
    $dst = Join-Path $Target $_.FullName.Substring($stage.Length + 1)
    New-Item -ItemType Directory -Force -Path (Split-Path $dst) | Out-Null
    Copy-Item $_.FullName $dst -Force
}
Remove-Item $stage -Recurse -Force

# t7kb 3 shipped a standalone bridge it injected into Radiant, with its own
# files. A Radiant still running one keeps that DLL locked: the next update
# removes it.
Get-ChildItem (Join-Path $Target "bridge") -File -ErrorAction SilentlyContinue |
    Where-Object { $_.Name -like "T7RadiantBridge-*.dll" -or $_.Name -in "MinHook-LICENSE.txt", "T7RadiantBridge.log" } |
    ForEach-Object { try { Remove-Item $_.FullName -Force -ErrorAction Stop } catch {} }

# The database changes far less often than the binary: the one already here
# stays when it is the release's. Its zip's hash tells; with the zip deleted to
# save its space, t7kb.db is the database of the release the install stamped.
# When neither can say, the zip downloads.
$installed = $null
if (Test-Path $dbZip) {
    $installed = "sha256:$((Get-FileHash $dbZip -Algorithm SHA256).Hash)"
} elseif ((Test-Path $db) -and (Test-Path $stamp)) {
    $installed = Get-DatabaseDigest (Get-ReleaseInfo "tags/$((Get-Content $stamp -Raw).Trim())")
}
if ($installed -and $installed -eq (Get-DatabaseDigest $release)) {
    Write-Host "  the database is the release's: kept"
} else {
    Get-Release "t7kb.db.zip" $dbZip
}
# Left zipped on purpose: the binary unpacks it on its next start, when
# t7kb.db is missing. A t7kb.db older than the zip wasn't unpacked from it
# (a new zip, or an update that failed before this line): it goes.
if ((Test-Path $db) -and (Test-Path $dbZip) -and (Get-Item $db).LastWriteTime -lt (Get-Item $dbZip).LastWriteTime) {
    Remove-Item $db -Force
}

# Unknown when the API couldn't say: the next run updates it.
if ($release) { Set-Content $stamp $release.tag_name } else { Remove-Item $stamp -Force -ErrorAction SilentlyContinue }

if ($updating) {
    $dbNote = "The first one to start unpacks the new database (~3.3 GB, about 20 s, once)."
    if (Test-Path $db) { $dbNote = "Its database didn't change: kept." }
    Write-Host @"

t7kb updated.  Binary: $exe
Its MCP server was stopped: restart your agent sessions.
$dbNote
"@
} else {
    Write-Host @"

t7kb installed.  Binary: $exe

Register it as an MCP server in your agent (command + args):
    command: $exe
    args:    ["mcp"]

The database unpacks automatically the first time the server runs.
See the README for per-client config (Claude Code, Codex, OpenCode, Copilot, Cursor).
"@
}
