#!/bin/sh

set -eu

# Builds Gundo with the GitHub fine-grained token embedded in the executable.
# Usage:
#   ./build.sh                         Interactive common/custom build menu
#   ./build.sh <output> <GOOS> <GOARCH>
#   Example: ./build.sh gundo.exe windows amd64
#
# The .env file is read only by this build script. Gundo never reads GITHUB_TOKEN
# or other environment variables at runtime.
ENV_FILE="${GITHUB_BUILD_ENV:-.env}"

select_target() {
	printf '\nGundo build menu\n'
	printf '  1. macOS Apple Silicon (darwin/arm64)\n'
	printf '  2. macOS Intel (darwin/amd64)\n'
	printf '  3. Windows x64 (windows/amd64)\n'
	printf '  4. Windows ARM64 (windows/arm64)\n'
	printf '  5. Linux x64 (linux/amd64)\n'
	printf '  6. Linux ARM64 (linux/arm64)\n'
	printf '  7. Custom target\n'
	printf '  8. Cancel\n'
	printf 'Choose a build: '
	read -r choice

	case "$choice" in
		1) OUTPUT="gundo-macos-arm64"; TARGET_GOOS="darwin"; TARGET_GOARCH="arm64" ;; 
		2) OUTPUT="gundo-macos-amd64"; TARGET_GOOS="darwin"; TARGET_GOARCH="amd64" ;; 
		3) OUTPUT="gundo.exe"; TARGET_GOOS="windows"; TARGET_GOARCH="amd64" ;; 
		4) OUTPUT="gundo-arm64.exe"; TARGET_GOOS="windows"; TARGET_GOARCH="arm64" ;; 
		5) OUTPUT="gundo-linux-amd64"; TARGET_GOOS="linux"; TARGET_GOARCH="amd64" ;; 
		6) OUTPUT="gundo-linux-arm64"; TARGET_GOOS="linux"; TARGET_GOARCH="arm64" ;; 
		7)
			printf 'Choose custom GOOS (1=linux, 2=darwin, 3=windows): '
			read -r os_choice
			case "$os_choice" in
				1) TARGET_GOOS="linux" ;;
				2) TARGET_GOOS="darwin" ;;
				3) TARGET_GOOS="windows" ;;
				*) printf 'Cancelled: invalid GOOS selection.\n' >&2; exit 1 ;;
			esac

			printf 'Choose custom GOARCH (1=amd64, 2=arm64): '
			read -r arch_choice
			case "$arch_choice" in
				1) TARGET_GOARCH="amd64" ;;
				2) TARGET_GOARCH="arm64" ;;
				*) printf 'Cancelled: invalid GOARCH selection.\n' >&2; exit 1 ;;
			esac

			printf 'Output filename [%s]: ' "gundo-$TARGET_GOOS-$TARGET_GOARCH"
			read -r custom_output
			if [ -n "$custom_output" ]; then
				OUTPUT="$custom_output"
			else
				OUTPUT="gundo-$TARGET_GOOS-$TARGET_GOARCH"
			fi
			;;
		8) printf 'Build cancelled.\n'; exit 0 ;; 
		*) printf 'Cancelled: invalid build selection.\n' >&2; exit 1 ;;
	esac
}

if [ "$#" -eq 0 ]; then
	select_target
elif [ "$#" -eq 3 ]; then
	OUTPUT="$1"
	TARGET_GOOS="$2"
	TARGET_GOARCH="$3"
else
	printf 'Usage: ./build.sh OR ./build.sh <output> <GOOS> <GOARCH>\n' >&2
	exit 1
fi

case "$TARGET_GOOS" in
	linux|darwin|windows) ;;
	*)
		printf 'Build failed: unsupported GOOS %s. Use linux, darwin, or windows.\n' "$TARGET_GOOS" >&2
		exit 1
		;;
esac

case "$TARGET_GOARCH" in
	amd64|arm64) ;;
	*)
		printf 'Build failed: unsupported GOARCH %s. Use amd64 or arm64.\n' "$TARGET_GOARCH" >&2
		exit 1
		;;
esac

if [ ! -f "$ENV_FILE" ]; then
	printf 'Build failed: %s was not found. Copy .env.example to %s and add your token.\n' "$ENV_FILE" "$ENV_FILE" >&2
	exit 1
fi

token=""
while IFS= read -r line || [ -n "$line" ]; do
	line=${line%"$(printf '\r')"}
	case "$line" in
		GITHUB_TOKEN=*) token=${line#GITHUB_TOKEN=} ;;
	esac
done < "$ENV_FILE"

# Do not allow whitespace or shell-provided quotes to become part of the token.
token=$(printf '%s' "$token" | sed 's/^"//; s/^'"'"'//; s/"$//; s/'"'"'$//')

if [ -z "$token" ]; then
	printf 'Build failed: GITHUB_TOKEN is missing or empty in %s.\n' "$ENV_FILE" >&2
	exit 1
fi

case "$token" in
	*[![:alnum:]_.~-]*)
		printf 'Build failed: GITHUB_TOKEN contains unsupported characters or whitespace.\n' >&2
		exit 1
		;;
esac

# -X replaces the package variable before the executable is linked. GOOS and
# GOARCH select the target platform, while CGO is disabled so cross-builds do
# not accidentally depend on host C libraries.
# Build the dispatcher and both role binaries with the same linker-injected token.
# The root dispatcher locates controller/controller or agent/agent when it starts
# a role, so those sibling binaries must also be rebuilt for the target platform.
CGO_ENABLED=0 GOOS="$TARGET_GOOS" GOARCH="$TARGET_GOARCH" go build \
	-ldflags "-X gundo/shared.embeddedGitHubToken=$token" \
	-o "$OUTPUT" \
	.

if [ "$TARGET_GOOS" = "windows" ]; then
	CONTROLLER_OUTPUT="controller/controller.exe"
	AGENT_OUTPUT="agent/agent.exe"
else
	CONTROLLER_OUTPUT="controller/controller"
	AGENT_OUTPUT="agent/agent"
fi

CGO_ENABLED=0 GOOS="$TARGET_GOOS" GOARCH="$TARGET_GOARCH" go build \
	-ldflags "-X gundo/shared.embeddedGitHubToken=$token" \
	-o "$CONTROLLER_OUTPUT" \
	./controller

CGO_ENABLED=0 GOOS="$TARGET_GOOS" GOARCH="$TARGET_GOARCH" go build \
	-ldflags "-X gundo/shared.embeddedGitHubToken=$token" \
	-o "$AGENT_OUTPUT" \
	./agent

printf 'Built %s, %s, and %s for %s/%s with the GitHub token embedded.\n' \
	"$OUTPUT" "$CONTROLLER_OUTPUT" "$AGENT_OUTPUT" "$TARGET_GOOS" "$TARGET_GOARCH"
