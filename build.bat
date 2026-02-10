@echo off
echo Building HTTP File Server...

REM 设置版本信息
set VERSION=1.0.0
set BUILD_TIME=%date% %time%

REM 创建输出目录
if not exist dist mkdir dist

REM 编译不同平台的版本
echo Building for Linux amd64...
set GOOS=linux
set GOARCH=amd64
go build -ldflags "-s -w" -o dist/http-file-server-linux-amd64

echo Building for Linux arm64...
set GOOS=linux
set GOARCH=arm64
go build -ldflags "-s -w" -o dist/http-file-server-linux-arm64

echo Building for Windows amd64...
set GOOS=windows
set GOARCH=amd64
go build -ldflags "-s -w" -o dist/http-file-server-windows-amd64.exe

echo Building for macOS amd64...
set GOOS=darwin
set GOARCH=amd64
go build -ldflags "-s -w" -o dist/http-file-server-darwin-amd64

echo Building for macOS arm64...
set GOOS=darwin
set GOARCH=arm64
go build -ldflags "-s -w" -o dist/http-file-server-darwin-arm64

echo Build completed! Binaries are in .\dist\
dir dist\

REM 清理环境变量
set GOOS=
set GOARCH=
