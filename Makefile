.DEFAULT_GOAL := build

ODIR=bin

ifeq ($(OS),)
    UNAME_S := $(shell uname -s)
    ifeq ($(UNAME_S),Linux)
		TARGET_OS=linux
    endif
    ifeq ($(UNAME_S),Darwin)
		TARGET_OS=darwin
    endif
    UNAME_P := $(shell uname -p)
    ifeq ($(UNAME_P),x86_64)
		TARGET_ARCH=amd64
    endif
    ifneq ($(filter arm%,$(UNAME_P)),)
		TARGET_ARCH=arm64
    endif
else
	@echo "Could not automatically detect the OS & Architecture. Please use a specific build command such as: linux, mac, or windows to build for your target."
endif

help: # Show help for each of the Makefile recipes.
	@grep -E '^[a-zA-Z0-9 -]+:.*#'  Makefile | sort | while read -r l; do printf "\033[1;32m$$(echo $$l | cut -f 1 -d':')\033[00m:$$(echo $$l | cut -f 2- -d'#')\n"; done

build: # Build the project for your current OS.
	CGO_ENABLED=0 GOOS=$(TARGET_OS) GOARCH=$(TARGET_ARCH) go build -o $(ODIR)/soloterm_$(TARGET_OS)_$(TARGET_ARCH)

linux: # Build the arm64 and x86/x64 binaries for Linux systems.
	@echo "Building arm64 binary"
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -o $(ODIR)/soloterm_Linux_arm64 .

	@echo "Building x86/x64 binary"
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -o $(ODIR)/soloterm_Linux_x86_64 .

mac: # Build the arm64 and x86/x64 binaries for Mac systems.
	@echo "Building arm64 binary"
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -o $(ODIR)/soloterm_Darwin_arm64 .

	@echo "Building x86/x64 binary"
	CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build -o $(ODIR)/soloterm_Darwin_x86_64 .

windows: # Build the arm64 and x86/x64 executables for Windows systems.
	@echo "Building arm64 binary"
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -o $(ODIR)/soloterm_Windows_arm64.exe .

	@echo "Building x86/x64 binary"
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o $(ODIR)/soloterm_Windows_x86_64.exe .


release: # Builds soloterm for all systems.
	@echo "Building soloterm for all platforms..."

	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -o $(ODIR)/soloterm_Darwin_arm64 .
	CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build -o $(ODIR)/soloterm_Darwin_x86_64 .
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -o $(ODIR)/soloterm_Linux_arm64 .
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -o $(ODIR)/soloterm_Linux_x86_64 .
	CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -o $(ODIR)/soloterm_Windows_arm64.exe .
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -o $(ODIR)/soloterm_Windows_x86_64.exe .

	@echo "Done."

.PHONY: clean

clean: # Removes any build binaries / executables from the bin folder.
	rm -f $(ODIR)/*
