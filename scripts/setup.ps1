$ErrorActionPreference = 'Stop'
go mod download
if ($LASTEXITCODE -ne 0) { throw 'Go module download failed' }
$source = Get-Content -LiteralPath 'internal/sandbox/sandbox.go' -Raw
$image = [regex]::Match($source, '(?m)^const Image = "([^"]+)"').Groups[1].Value
if (!$image) { throw 'Could not identify the pinned PostgreSQL image' }
docker pull $image
if ($LASTEXITCODE -ne 0) { throw 'PostgreSQL image pull failed' }
go build -trimpath -o bin/revault.exe ./cmd/revault
if ($LASTEXITCODE -ne 0) { throw 'Go build failed' }
