param(
    [Parameter(Mandatory)]
    [string]$Compiler,

    [Parameter(Mandatory)]
    [string]$WebViewBootstrapper
)

$ErrorActionPreference = 'Stop'
$compilerPath = (Resolve-Path -LiteralPath $Compiler).Path
$bootstrapperPath = (Resolve-Path -LiteralPath $WebViewBootstrapper).Path
$signature = Get-AuthenticodeSignature -LiteralPath $bootstrapperPath
if ($signature.Status -ne 'Valid' -or $signature.SignerCertificate.Subject -notmatch 'Microsoft Corporation') {
    throw 'The WebView2 bootstrapper must have a valid Microsoft signature.'
}

$root = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../..'))
$output = Join-Path $root 'bin'
$payloads = Join-Path $output 'windows-installer'
$null = New-Item -ItemType Directory -Path $payloads -Force
$exePath = Join-Path $payloads 'Exitnode.exe'
$icoPath = Join-Path $payloads 'Exitnode.ico'

# GPT: Package the same GUI binary for both roles and stamp it with the version in buildinfo.
$previousTarget = $env:GOOS, $env:GOARCH, $env:CGO_ENABLED
Push-Location -LiteralPath $root
try {
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    & go build -trimpath -ldflags '-H=windowsgui -s -w' -o $exePath ./cmd/proxy
    if ($LASTEXITCODE -ne 0) { throw 'Exitnode build failed.' }

    $releaseVersion = & go run ./deploy/windows-installer $icoPath
    if ($LASTEXITCODE -ne 0 -or $releaseVersion -notmatch '^\d+\.\d+\.\d+$') {
        throw 'Version icon generation failed.'
    }

    $defines = @("/DReleaseVersion=$releaseVersion", "/DAppExe=$exePath", "/DAppIcon=$icoPath", "/DWebViewSetup=$bootstrapperPath")
    & $compilerPath @defines "/O$output" (Join-Path $PSScriptRoot 'exitnode.iss')
    if ($LASTEXITCODE -ne 0) { throw 'Installer compilation failed.' }

    Get-Item -LiteralPath (Join-Path $output "Exitnode-$releaseVersion-windows-x64-setup.exe")
} finally {
    $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = $previousTarget
    Pop-Location
}