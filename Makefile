# Géomètre — édition Audit du moteur de console commun (socle/console).
# Build et cross-compilation (CGO désactivé : binaires statiques).
# Convention commune de la suite (voir github.com/maxb1906/socle/CONTRACT.md).

BINARY   := geometre
PKG      := ./cmd/geometre
DIST     := dist
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null | sed 's/^v//' || echo dev)
LDFLAGS  := -s -w -X main.version=$(VERSION)
GOFLAGS  := -trimpath
# Console : Windows amd64 et arm64 ; linux pour les tests sur la devbox uniquement.
PLATFORMS := windows/amd64 windows/arm64 linux/amd64 linux/arm64
# Balises exigées par Wails pour une fenêtre de production (sans le CLI Wails).
WINTAGS  := desktop,production

export CGO_ENABLED := 0

.PHONY: all build test vet fmt fmt-check build-all windows clean winres bundle $(PLATFORMS)

all: fmt-check vet test build-all

## build : binaire pour la machine courante dans dist/
build:
	go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(DIST)/$(BINARY) $(PKG)

test:
	go test ./...

vet:
	go vet ./...
	GOOS=windows GOARCH=amd64 go vet -tags $(WINTAGS) ./...
	GOOS=windows GOARCH=arm64 go vet -tags $(WINTAGS) ./...

fmt:
	gofmt -w .

fmt-check:
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "Fichiers non formatés :"; echo "$$out"; exit 1; fi

## windows : cible prioritaire (windows/amd64)
windows: windows/amd64

build-all: $(PLATFORMS)

# La fenêtre (Svelte 5) fait partie du moteur commun : socle/console/frontend,
# construit et versionné dans le socle.
$(PLATFORMS): winres
	$(eval OS := $(word 1,$(subst /, ,$@)))
	$(eval ARCH := $(word 2,$(subst /, ,$@)))
	GOOS=$(OS) GOARCH=$(ARCH) go build $(GOFLAGS) $(if $(filter windows,$(OS)),-tags $(WINTAGS),) -ldflags "$(LDFLAGS)" \
		-o $(DIST)/$(BINARY)-$(OS)-$(ARCH)$(if $(filter windows,$(OS)),.exe,) $(PKG)

## winres : icône, manifeste et version de l'exe (cmd/geometre/rsrc_windows_*.syso)
winres:
	go run ./tools/winres -version $(VERSION)

## bundle : bundle de la suite (console + outils + outils/manifest.json), outil commun du socle
bundle: windows/amd64 windows/arm64
	go run github.com/maxb1906/socle/v2/console/cmd/bundle -version $(VERSION) -lock outils.lock.json -console $(DIST) -out bundle

clean:
	rm -rf $(DIST) bundle cmd/geometre/rsrc_windows_*.syso
