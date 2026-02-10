#!/bin/bash

echo "Building HTTP File Server..."

# 设置版本信息
VERSION="1.0.0"
BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S')

# 创建输出目录
mkdir -p dist

# 编译不同平台的版本
echo "Building for Linux amd64..."
GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o dist/http-file-server-linux-amd64

echo "Building for Linux arm64..."
GOOS=linux GOARCH=arm64 go build -ldflags "-s -w" -o dist/http-file-server-linux-arm64

echo "Building for Windows amd64..."
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o dist/http-file-server-windows-amd64.exe

echo "Building for macOS amd64..."
GOOS=darwin GOARCH=amd64 go build -ldflags "-s -w" -o dist/http-file-server-darwin-amd64

echo "Building for macOS arm64..."
GOOS=darwin GOARCH=arm64 go build -ldflags "-s -w" -o dist/http-file-server-darwin-arm64

echo "Build completed! Binaries are in ./dist/"
ls -lh dist/
