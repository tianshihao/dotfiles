#Requires -Version 5.1
# Run from any directory. Only the build output belongs in the checkout.
[CmdletBinding()]
param([switch]$CheckOnly, [switch]$Clean, [switch]$DryRun)
if ($DryRun -and -not $Clean) { throw 'Use -Clean -DryRun' }

$ErrorActionPreference = 'Stop'

function Get-DotctlGoVersion([string]$Exe) {
    if (-not $Exe -or -not (Test-Path -LiteralPath $Exe -PathType Leaf)) { return }
    try {
        $output = & $Exe version 2>$null
        if ($LASTEXITCODE -eq 0 -and $output -match '^go version go(\d+\.\d+(?:\.\d+)?) ') {
            return [version]$Matches[1]
        }
    } catch {
        # An unusable PATH installation can be replaced by the private toolchain.
        Write-Verbose "Cannot run $Exe"
    }
}

function Install-DotctlGo([string]$Cache, [string]$Destination, [string]$Archive, [string]$Hash) {
    $null = [IO.Directory]::CreateDirectory($Cache)
    $base = [IO.Path]::GetFullPath($Cache)
    $stage = Join-Path $base ('setup-' + [guid]::NewGuid().ToString('N'))
    $null = New-Item -Path $stage -ItemType Directory
    $tls = [Net.ServicePointManager]::SecurityProtocol
    $ProgressPreference = 'SilentlyContinue'
    try {
        [Net.ServicePointManager]::SecurityProtocol = $tls -bor [Net.SecurityProtocolType]::Tls12
        $zip = Join-Path $stage $Archive
        $localArchive = Join-Path $base $Archive
        if (Test-Path -LiteralPath $localArchive -PathType Leaf) {
            Write-Host "Using local archive $localArchive"
            Copy-Item -LiteralPath $localArchive -Destination $zip
        } else {
            Write-Host "Downloading https://go.dev/dl/$Archive"
            Invoke-WebRequest -UseBasicParsing -Uri "https://go.dev/dl/$Archive" -OutFile $zip
        }
        if ((Get-FileHash -LiteralPath $zip -Algorithm SHA256).Hash -ne $Hash) {
            throw "SHA256 mismatch for $Archive. The archive will not be installed."
        }
        Add-Type -AssemblyName System.IO.Compression.FileSystem
        [IO.Compression.ZipFile]::ExtractToDirectory($zip, $stage)
        if ((Get-DotctlGoVersion (Join-Path $stage 'go\bin\go.exe')) -lt [version]'1.25') {
            throw "Unusable Go toolchain in $Archive"
        }
        # Publish the verified tree only after a complete extraction.
        [IO.Directory]::Move((Join-Path $stage 'go'), $Destination)
    } finally {
        [Net.ServicePointManager]::SecurityProtocol = $tls
        $temp = Get-Item -LiteralPath $stage -Force
        if ($temp.Parent.FullName -eq $base -and $temp.Name -match '^setup-[0-9a-f]{32}$' -and
            -not ($temp.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
            Remove-Item -LiteralPath $temp.FullName -Recurse -Force
        }
    }
}

$cpu = $env:PROCESSOR_ARCHITEW6432
if (-not $cpu) { $cpu = $env:PROCESSOR_ARCHITECTURE }
$arch = switch ($cpu) {
    'AMD64' { 'amd64' }
    'ARM64' { 'arm64' }
    default { throw "Unsupported Windows architecture: $cpu" }
}

$saved = @{}
foreach ($key in 'GOTOOLCHAIN','GOROOT','GOWORK','GOOS','GOARCH','GOAMD64','CGO_ENABLED') {
    $saved[$key] = [Environment]::GetEnvironmentVariable($key, 'Process')
}
Push-Location -LiteralPath $PSScriptRoot
try {
    if (-not (Test-Path -LiteralPath 'go.mod' -PathType Leaf) -or
        -not (Test-Path -LiteralPath 'cmd\dotctl\main.go' -PathType Leaf)) {
        throw 'Missing dotctl source files.'
    }
    $env:GOTOOLCHAIN = 'local'
    $env:GOROOT = $null
    $env:GOWORK = 'off'
    $env:GOOS = 'windows'
    $env:GOARCH = $arch
    $env:GOAMD64 = 'v1'
    $env:CGO_ENABLED = '0'

    $command = Get-Command go.exe -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    $go = if ($command) { $command.Source }
    $version = Get-DotctlGoVersion $go
    if ($version -lt [version]'1.25') {
        $pattern = "^([0-9a-f]{64})  (go\d+\.\d+\.\d+\.windows-$arch\.zip)$"
        $records = @(Get-Content -LiteralPath 'tools\go-toolchain.txt' | Where-Object { $_ -match $pattern })
        if ($records.Count -ne 1 -or $records[0] -notmatch $pattern) {
            throw "Expected one Windows $arch archive in tools/go-toolchain.txt"
        }
        $hash, $archive = $Matches[1], $Matches[2]
        $cache = $env:DOTCTL_CACHE
        if (-not $cache) {
            $local = $env:LOCALAPPDATA
            if (-not $local -or $local -match '#!sandbox') { $local = Join-Path $HOME 'AppData\Local' }
            $cache = Join-Path $local 'dotctl'
        }
        if ($cache -notmatch '^(?:[a-z]:[\\/]|\\\\)') { throw 'DOTCTL_CACHE must be an absolute path.' }
        $destination = Join-Path $cache ([IO.Path]::GetFileNameWithoutExtension($archive))
        $go = Join-Path $destination 'bin\go.exe'
        if (-not (Test-Path -LiteralPath $destination)) {
            if ($CheckOnly) {
                $localArchive = Join-Path $cache $archive
                if (Test-Path -LiteralPath $localArchive -PathType Leaf) {
                    Write-Host "Would verify local archive $localArchive for $go"
                } else {
                    Write-Host "Would download and verify https://go.dev/dl/$archive for $go"
                }
                return
            }
            Install-DotctlGo $cache $destination $archive $hash
        }
        $version = Get-DotctlGoVersion $go
        if ($version -lt [version]'1.25') { throw "Invalid cached toolchain at $destination" }
    }
    Write-Host "Go $version at $go (windows/$arch)"
    if ($CheckOnly) { return }
    if ($Clean) {
        if ($DryRun) { & $go run ./cmd/clean --dry-run } else { & $go run ./cmd/clean }
        if ($LASTEXITCODE -ne 0) { throw "clean failed (exit $LASTEXITCODE)" }
        return
    }
    $output = Get-Item -LiteralPath '.\dotctl.exe' -Force -ErrorAction SilentlyContinue
    if ($output -and ($output.PSIsContainer -or ($output.Attributes -band [IO.FileAttributes]::ReparsePoint))) {
        throw 'Refusing to replace a directory or link at .\dotctl.exe.'
    }
    & $go build -trimpath -o .\dotctl.exe ./cmd/dotctl
    if ($LASTEXITCODE -ne 0) { throw "go build failed (exit $LASTEXITCODE)" }
    Write-Host "Built $PSScriptRoot\dotctl.exe"
    Write-Host 'From the repository root, run .\dotctl.exe or .\dotctl.exe status'
} finally {
    Pop-Location
    foreach ($key in $saved.Keys) {
        [Environment]::SetEnvironmentVariable($key, $saved[$key], 'Process')
    }
}
