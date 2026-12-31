#!/bin/sh

set -eu

# Builds the Gundo MCP server with the existing build-time GitHub token.
# Usage:
#   ./build-mcp.sh
#   ./build-mcp.sh gundo-mcp darwin arm64
#   ./build-mcp.sh gundo-mcp.exe windows amd64

ENV_FILE="${GITHUB_BUILD_ENV:-.env}"
OUTPUT="gundo-mcp"
TARGET_GOOS="$(go env GOOS)"
TARGET_GOARCH="$(go env GOARCH)"

if [ "$#" -eq 3 ]; then
	OUTPUT="$1"
	TARGET_GOOS="$2"
	TARGET_GOARCH="$3"
elif [ "$#" -ne 0 ]; then
	printf 'Usage: ./build-mcp.sh [output GOOS GOARCH]\n' >&2
	exit 1
fi

if [ ! -f "$ENV_FILE" ]; then
	printf 'Build failed: %s was not found. Copy .env.example to %s and add GITHUB_TOKEN.\n' "$ENV_FILE" "$ENV_FILE" >&2
	exit 1
fi

token=""
while IFS= read -r line || [ -n "$line" ]; do
	line=${line%"$(printf '\r')"}
	case "$line" in
		GITHUB_TOKEN=*) token=${line#GITHUB_TOKEN=} ;; 
	esac
done < "$ENV_FILE"

TOKEN=$(printf '%s' "$token" | sed 's/^"//; s/^'"'"'//; s/"$//; s/'"'"'$//')

if [ -z "$TOKEN" ]; then
	printf 'Build failed: GITHUB_TOKEN is missing or empty in %s.\n' "$ENV_FILE" >&2
	exit 1
fi

case "$TOKEN" in
	*[![:alnum:]_.~-]*)
		printf 'Build failed: GITHUB_TOKEN contains unsupported characters or whitespace.\n' >&2
		exit 1
		;;
esac

case "$TARGET_GOOS" in
	linux|darwin|windows) ;;
	*) printf 'Build failed: unsupported GOOS %s.\n' "$TARGET_GOOS" >&2; exit 1 ;;
esac

case "$TARGET_GOARCH" in
	amd64|arm64) ;;
	*) printf 'Build failed: unsupported GOARCH %s.\n' "$TARGET_GOARCH" >&2; exit 1 ;;
esac

CGO_ENABLED=0 GOOS="$TARGET_GOOS" GOARCH="$TARGET_GOARCH" go build \
	-ldflags "-X gundo/shared.embeddedGitHubToken=$TOKEN" \
	-o "$OUTPUT" \
	./cmd/mcp

printf 'Built %s for %s/%s with the GitHub token embedded.\n' \
	"$OUTPUT" "$TARGET_GOOS" "$TARGET_GOARCH"
