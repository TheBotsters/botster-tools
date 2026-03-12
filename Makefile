.PHONY: build install clean build-linux-amd64 build-darwin-arm64

BINDIR ?= ~/.local/bin
BINS = seklist sekdo sekgit

build:
	@for b in $(BINS); do \
		echo "Building $$b..."; \
		go build -o bin/$$b ./cmd/$$b; \
	done
	@echo "Done. Binaries in ./bin/"

install: build
	@mkdir -p $(BINDIR)
	@for b in $(BINS); do \
		cp bin/$$b $(BINDIR)/$$b; \
		echo "Installed $(BINDIR)/$$b"; \
	done

build-linux-amd64:
	@for b in $(BINS); do \
		GOOS=linux GOARCH=amd64 go build -o bin/$$b-linux-amd64 ./cmd/$$b; \
	done

build-darwin-arm64:
	@for b in $(BINS); do \
		GOOS=darwin GOARCH=arm64 go build -o bin/$$b-darwin-arm64 ./cmd/$$b; \
	done

clean:
	rm -rf bin/
