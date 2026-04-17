#!/bin/sh
# install.sh — fetch, verify, and install the Sparq .deb.
#
# Usage:
#   curl -fsSL https://sparq.example/install.sh | sudo sh
#   sudo sh install.sh --release v0.1.0
#   sudo sh install.sh --local ./dist/sparq_0.1.0_arm64.deb
#
# Verifies SHA-256 before handing to dpkg; exits non-zero on any check failure.

set -eu

REPO="Wibjibit/Sparq-Star"
ARCH=${SPARQ_ARCH:-arm64}
RELEASE=""
LOCAL=""

die() {
    echo "install: $1" >&2
    exit 1
}

usage() {
    cat <<'USAGE'
Usage: install.sh [--release <tag>] [--local <path>]

  --release <tag>   Install a specific release tag (e.g. v0.1.0). Defaults to latest.
  --local   <path>  Install from a local .deb file; a .sha256 sidecar next to it is required.
  -h, --help        Show this help.
USAGE
}

while [ $# -gt 0 ]; do
    case "$1" in
        --release)
            [ $# -ge 2 ] || die "--release requires an argument"
            RELEASE=$2
            shift 2
            ;;
        --local)
            [ $# -ge 2 ] || die "--local requires an argument"
            LOCAL=$2
            shift 2
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            die "unknown argument: $1"
            ;;
    esac
done

if [ "$(id -u)" -ne 0 ]; then
    die "must run as root (try: sudo sh install.sh ...)"
fi

# Verify presence of the tools we actually need before doing any network I/O.
for tool in sha256sum dpkg; do
    if ! command -v "$tool" >/dev/null 2>&1; then
        die "required tool not found: $tool"
    fi
done

verify_sha() {
    deb=$1
    sha=$2
    # sha256sum -c expects "<hash>  <filename>" relative to CWD.
    work=$(dirname "$deb")
    name=$(basename "$deb")
    shaname=$(basename "$sha")
    (cd "$work" && sha256sum -c "$shaname") \
        || die "SHA256 verification failed for $name"
}

if [ -n "$LOCAL" ]; then
    [ -f "$LOCAL" ] || die "local file not found: $LOCAL"
    [ -f "${LOCAL}.sha256" ] || die "expected sha256 sidecar: ${LOCAL}.sha256"
    verify_sha "$LOCAL" "${LOCAL}.sha256"
    dpkg -i "$LOCAL"
    exit 0
fi

if ! command -v curl >/dev/null 2>&1; then
    die "curl is required for release downloads"
fi

if [ -z "$RELEASE" ]; then
    # GitHub's "latest" HTML redirect lets us recover the tag without needing jq or
    # API auth — follow the redirect and take the final path segment.
    LATEST_URL=$(curl -fsSLI -o /dev/null -w '%{url_effective}' \
        "https://github.com/$REPO/releases/latest") \
        || die "failed to resolve latest release"
    RELEASE=${LATEST_URL##*/}
    [ -n "$RELEASE" ] || die "could not parse latest release tag from $LATEST_URL"
fi

VERSION=${RELEASE#v}
BASE_URL="https://github.com/$REPO/releases/download/$RELEASE"
DEB_NAME="sparq_${VERSION}_${ARCH}.deb"
SHA_NAME="${DEB_NAME}.sha256"

TMPDIR=$(mktemp -d)
trap 'rm -rf "$TMPDIR"' EXIT INT TERM

echo "downloading $BASE_URL/$DEB_NAME"
curl -fsSL -o "$TMPDIR/$DEB_NAME" "$BASE_URL/$DEB_NAME" \
    || die "failed to download $DEB_NAME"

echo "downloading $BASE_URL/$SHA_NAME"
curl -fsSL -o "$TMPDIR/$SHA_NAME" "$BASE_URL/$SHA_NAME" \
    || die "failed to download $SHA_NAME"

verify_sha "$TMPDIR/$DEB_NAME" "$TMPDIR/$SHA_NAME"

echo "installing $DEB_NAME"
dpkg -i "$TMPDIR/$DEB_NAME"

echo "sparq installed. dashboard: http://$(hostname).local:8080"
