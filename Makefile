PACKAGE_NAME=ks
PACKAGE_VERSION=0.1.0
BINARIES := $(notdir $(shell find cmd -mindepth 1 -maxdepth 1 -type d))

.PHONY: $(BINARIES)
.PHONY: all
.PHONY: build
.PHONY: vet
.PHONY: staticcheck
.PHONY: lint
.PHONY: clean
.PHONY: install-deps

all: vet lint staticcheck test build
build: $(BINARIES)

$(BINARIES):
	@echo "*** building $@"
	@cd cmd/$@ && go build -o ../../bin/$@

test:
	@echo "*** $@"
	@go test ./...

vet:
	@echo "*** $@"
	@go vet ./...

staticcheck:
	@echo "*** $@"
	@staticcheck ./...

lint:
	@echo "*** $@"
	@revive ./...

clean:
	@echo "*** cleaning binaries"
	@rm -rf bin

count:
	@gocloc --not-match-d='gen/' .

gosec:
	@echo "*** scanning for security issues..."
	@gosec -terse -exclude-generated ./...

install-deps:
	@go install github.com/mgechev/revive@latest
	@go install honnef.co/go/tools/cmd/staticcheck@latest
	@go install github.com/bufbuild/buf/cmd/buf@v1.54.0
	@go install github.com/securego/gosec/v2/cmd/gosec@latest