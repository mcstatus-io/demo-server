# Variables
BINARY := bin/main
SOURCES := $(filter-out %_test.go,$(wildcard src/*.go))

# Build for the current platform
build:
	go build -o $(BINARY) $(SOURCES)

# Build for Linux
build-linux: GOOS := linux
build-linux: EXTENSION := 
build-linux: build-cross

# Build for Windows
build-windows: GOOS := windows
build-windows: EXTENSION := .exe
build-windows: build-cross

# Cross-compile for a specific platform (used by build-linux and build-windows), whose GOOS and EXTENSION the recipe
# reads when it runs, once they are set
build-cross:
	GOOS=$(GOOS) go build -o $(BINARY)$(EXTENSION) $(SOURCES)

# Run the application
run: build
	./$(BINARY)

# Clean up generated files
.PHONY: clean
clean:
	rm -f $(BINARY) $(BINARY).exe
