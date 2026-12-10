#!/bin/sh
# installs track 

set -eu 

PKG="github.com/edwrdq/tracker/cmd/track@latest" 

info() { printf '\033[1;36m==>\033[0m %s\n' "$1"; }
warn() { printf '\033[1;36m==>\033[0m %s\n' "$1"; }
fail() { printf '\033[1;31merror:\033[0m %s\n' "$1" >&2; exit 1; }

# go 
if ! command -v go >/dev/null 2>&1; then 
    fail "Go is not installed. Get it from https://go.dev/dl/ and re-run this script" 
fi 
info "Using $(go version)"

# install 
info "Installing $PKG" 
go install "$PKG" || fail "go install failed" 

#find 
GOBIN="$(go env GOBIN)"
if [ -z "$GOBIN" ]; then 
    GOBIN="$(go env GOPATH)/bin" 
fi
info "Installed to $GOBIN/track" 

case ":$PATH:" in
    *":$GOBIN:"*) ;;
    *)
        warn "$GOBIN is not on your PATH. Add it:"
        echo "    bash/zsh:  echo 'export PATH=\"\$PATH:$GOBIN\"' >> ~/.bashrc"
        echo "    fish:      fish_add_path $GOBIN"
        ;;
esac

#api key
if [ -z "${SHIP24_API_KEY:-}" ]; then
    warn "SHIP24_API_KEY is not set. Get a free Tracking API key at https://www.ship24.com, then:"
    echo "    bash/zsh:  export SHIP24_API_KEY=\"apik_...\""
    echo "    fish:      set -Ux SHIP24_API_KEY apik_..."
fi
 
info "Done! Try: track <tracking-number>"