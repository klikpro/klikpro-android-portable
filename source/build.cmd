@echo off
cd /d "%~dp0"
go test ./... || exit /b 1
go vet ./... || exit /b 1
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags="-H=windowsgui -s -w" -o ..\KlikproAndroid.exe .
