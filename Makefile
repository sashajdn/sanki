.PHONY: build install check-go clean

MIN_GO_VERSION := 1.21
BINARY := sanki
INSTALL_PATH := /usr/local/bin

build: check-go
	go build -o $(BINARY) ./cmd/sanki

install: check-go
	go build -o $(BINARY) ./cmd/sanki
	mv $(BINARY) $(INSTALL_PATH)/
	@echo "Installed $(BINARY) to $(INSTALL_PATH)/$(BINARY)"

check-go:
	@which go > /dev/null || (echo "Error: Go is not installed. Please install Go $(MIN_GO_VERSION) or later." && exit 1)
	@go version | grep -q "go1\.\(2[1-9]\|[3-9][0-9]\)" || \
		(echo "Error: Go $(MIN_GO_VERSION) or later is required. Current version: $$(go version)" && exit 1)

clean:
	rm -f $(BINARY)

test:
	go test ./...
