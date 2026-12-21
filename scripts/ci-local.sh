#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

export PATH="$PATH:/usr/local/go/bin:$HOME/go/bin"

STEP() {
  printf "\n\033[1;34m==> %s\033[0m\n" "$1"
}

STEP "1/7 gofmt check"
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
  echo "gofmt needed:"
  echo "$unformatted"
  exit 1
fi

STEP "2/7 go vet"
go vet ./...

STEP "3/7 go test (-race)"
go test -race -timeout 20m -count=1 ./...

STEP "4/7 staticcheck"
STATICCHECK_VER="$(sed -n 's/^STATICCHECK_VERSION *?= *//p' Makefile | tr -d '\r')"
go run "honnef.co/go/tools/cmd/staticcheck@${STATICCHECK_VER}" ./...

STEP "5/7 web: openapi schema up to date"
cd "$ROOT/web"
./node_modules/.bin/openapi-typescript ../api/openapi.yaml | diff -u src/api/schema.d.ts -

STEP "6/7 web: typecheck, lint, test, build"
npm run typecheck
npm run lint
npm test
npm run build

STEP "7/7 static binary build"
cd "$ROOT"
CGO_ENABLED=0 go build -trimpath -o /dev/null ./cmd/rdpanel

printf "\n\033[1;32m✓ All local CI checks passed!\033[0m\n"
