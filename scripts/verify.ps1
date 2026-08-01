[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
$repository = Split-Path -Parent $PSScriptRoot
Push-Location $repository

try {
    $goCommand = Get-Command go -ErrorAction SilentlyContinue
    if (-not $goCommand) {
        $fallback = 'C:\Program Files\Go\bin\go.exe'
        if (Test-Path -LiteralPath $fallback) {
            $goCommand = Get-Item -LiteralPath $fallback
        }
    }

    $useContainer = $false
    if ($goCommand) {
        $go = $goCommand.Source
        if (-not $go) { $go = $goCommand.FullName }
        $gofmt = Join-Path (Split-Path -Parent $go) 'gofmt.exe'
        # Smart App Control can allow the installed compiler while blocking the
        # temporary test executables that it creates. Probe an actual test
        # binary so that verification selects the documented Docker fallback.
        $probe = Start-Process -FilePath $go -ArgumentList @('test', './tinycolor', '-run', '^$', '-count=1') -Wait -PassThru -WindowStyle Hidden
        $useContainer = $probe.ExitCode -ne 0
    } else {
        $useContainer = $true
    }

    if ($useContainer) {
        docker info *> $null
        if ($LASTEXITCODE -ne 0) {
            throw 'The host Go compiler is unavailable and Docker is not running'
        }
        Write-Host 'Host Go tools are not executable; verifying with official golang:1.26-alpine container'
        $mount = "${repository}:/src"
        $container = @('run', '--rm', '-v', $mount, '-w', '/src', 'golang:1.26-alpine')

        $unformatted = & docker @container gofmt -l .
        if ($LASTEXITCODE -ne 0) { throw 'container gofmt failed' }
        if ($unformatted) { throw "Go files require formatting:`n$($unformatted -join "`n")" }
        & docker @container go mod tidy
        if ($LASTEXITCODE -ne 0) { throw 'container go mod tidy failed' }
        & docker @container go vet ./...
        if ($LASTEXITCODE -ne 0) { throw 'container go vet failed' }
        & docker @container go test ./...
        if ($LASTEXITCODE -ne 0) { throw 'container go test failed' }
        & docker @container go build -trimpath -o bin/tinycolor ./cmd/tinycolor
        if ($LASTEXITCODE -ne 0) { throw 'container Linux build failed' }

        $response = '{"op":"inspect","input":"#ff000080"}' | & docker run --rm -i -v $mount -w /src golang:1.26-alpine ./bin/tinycolor
        if ($LASTEXITCODE -ne 0) { throw 'container CLI smoke test failed' }
        $parsed = $response | ConvertFrom-Json
        if (-not $parsed.valid -or $parsed.hex8 -ne 'ff000080') {
            throw "container CLI smoke response was unexpected: $response"
        }

        & docker run --rm -v $mount -w /src -e CGO_ENABLED=0 -e GOOS=windows -e GOARCH=amd64 golang:1.26-alpine go build -trimpath -o bin/tinycolor.exe ./cmd/tinycolor
        if ($LASTEXITCODE -ne 0) { throw 'container Windows build failed' }
    } else {
        $unformatted = & $gofmt -l .
        if ($LASTEXITCODE -ne 0) { throw 'gofmt failed' }
        if ($unformatted) { throw "Go files require formatting:`n$($unformatted -join "`n")" }

        & $go mod tidy
        if ($LASTEXITCODE -ne 0) { throw 'go mod tidy failed' }
        & $go vet ./...
        if ($LASTEXITCODE -ne 0) { throw 'go vet failed' }
        & $go test ./...
        if ($LASTEXITCODE -ne 0) { throw 'go test failed' }
        & $go build -trimpath -o bin/tinycolor.exe ./cmd/tinycolor
        if ($LASTEXITCODE -ne 0) { throw 'go build failed' }

        $response = '{"op":"inspect","input":"#ff000080"}' | & .\bin\tinycolor.exe
        if ($LASTEXITCODE -ne 0) { throw 'CLI smoke test failed' }
        $parsed = $response | ConvertFrom-Json
        if (-not $parsed.valid -or $parsed.hex8 -ne 'ff000080') {
            throw "CLI smoke response was unexpected: $response"
        }
    }

    Write-Host 'verification passed'
} finally {
    Pop-Location
}
