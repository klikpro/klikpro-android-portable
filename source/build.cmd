@echo off
setlocal
cd /d "%~dp0"
where go >nul 2>nul || (echo Install Go 1.22+ from https://go.dev/dl/ & exit /b 1)
go test ./... || exit /b 1
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go vet ./... || exit /b 1
go build -trimpath -ldflags="-H=windowsgui -s -w" -o ..\KlikproAndroid.exe . || exit /b 1
echo Build complete: ..\KlikproAndroid.exe
