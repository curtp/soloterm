#!/bin/bash

set -e

# Usage: build <GOOS> <GOARCH> <file name suffix>
build() {
    # Keep echo on its own line. Joining them with && would stop set -e from catching a failed build.
    CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -o "bin/soloterm_$3" .
    echo "  $3"
}

echo "Building soloterm for all platforms..."

build darwin  arm64 Darwin_arm64
build darwin  amd64 Darwin_x86_64
build linux   arm64 Linux_arm64
build linux   amd64 Linux_x86_64
build windows arm64 Windows_arm64.exe
build windows amd64 Windows_x86_64.exe

echo "Done."
