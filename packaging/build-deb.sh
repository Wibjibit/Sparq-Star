#!/bin/sh
# build-deb.sh — stage the Sparq .deb from pre-built binaries.
#
# Inputs (must exist):
#   dist/sparq-web               Go binary (arm64 by default)
#   dist/sparq-helper            Rust binary (arm64 by default)
#   configs/sparq.toml.example   Default config (owned by Agent A)
#   systemd/*.service, .socket   Unit files (this agent)
#   packaging/deb/DEBIAN/*       Maintainer scripts + control template
#
# Env:
#   SPARQ_VERSION  required, e.g. 0.1.0
#   SPARQ_ARCH     optional, defaults to arm64
#
# Outputs:
#   dist/sparq_${SPARQ_VERSION}_${SPARQ_ARCH}.deb
#   dist/sparq_${SPARQ_VERSION}_${SPARQ_ARCH}.deb.sha256
#
# Exits non-zero on any missing input or dpkg-deb failure.

set -eu

REPO_ROOT=$(cd "$(dirname "$0")/.." && pwd)
cd "$REPO_ROOT"

: "${SPARQ_VERSION:?SPARQ_VERSION must be set (e.g. 0.1.0)}"
SPARQ_ARCH=${SPARQ_ARCH:-arm64}

WEB_BIN="dist/sparq-web"
HELPER_BIN="dist/sparq-helper"
CONFIG_EXAMPLE="configs/sparq.toml.example"
UNITS_DIR="systemd"
DEB_META_DIR="packaging/deb/DEBIAN"

for f in "$WEB_BIN" "$HELPER_BIN" "$CONFIG_EXAMPLE"; do
    if [ ! -f "$f" ]; then
        echo "build-deb: missing required input: $f" >&2
        exit 1
    fi
done

for u in sparq-web.service sparq-helper.service sparq-helper.socket sparq-bootprep.service; do
    if [ ! -f "$UNITS_DIR/$u" ]; then
        echo "build-deb: missing unit file: $UNITS_DIR/$u" >&2
        exit 1
    fi
done

for s in control preinst postinst prerm postrm conffiles; do
    if [ ! -f "$DEB_META_DIR/$s" ]; then
        echo "build-deb: missing DEBIAN file: $DEB_META_DIR/$s" >&2
        exit 1
    fi
done

STAGE="dist/deb-staging"
rm -rf "$STAGE"
mkdir -p "$STAGE/DEBIAN"
mkdir -p "$STAGE/usr/bin"
mkdir -p "$STAGE/etc/sparq"
mkdir -p "$STAGE/usr/share/sparq"
mkdir -p "$STAGE/lib/systemd/system"

install -m 0755 "$WEB_BIN"    "$STAGE/usr/bin/sparq-web"
install -m 0755 "$HELPER_BIN" "$STAGE/usr/bin/sparq-helper"

# Conffile: shipped with the package at 0644. postinst only copies the default
# in if /etc/sparq/sparq.toml does not already exist, so upgrades preserve user edits.
install -m 0644 "$CONFIG_EXAMPLE" "$STAGE/etc/sparq/sparq.toml"
install -m 0644 "$CONFIG_EXAMPLE" "$STAGE/usr/share/sparq/sparq.toml.default"

for u in sparq-web.service sparq-helper.service sparq-helper.socket sparq-bootprep.service; do
    install -m 0644 "$UNITS_DIR/$u" "$STAGE/lib/systemd/system/$u"
done

# Substitute version + arch into the control template. sed delimiter is | to avoid
# collisions with any future path-ish values; current tokens are safe either way.
sed -e "s|__SPARQ_VERSION__|$SPARQ_VERSION|g" \
    -e "s|__SPARQ_ARCH__|$SPARQ_ARCH|g" \
    "$DEB_META_DIR/control" > "$STAGE/DEBIAN/control"

for s in preinst postinst prerm postrm; do
    install -m 0755 "$DEB_META_DIR/$s" "$STAGE/DEBIAN/$s"
done
install -m 0644 "$DEB_META_DIR/conffiles" "$STAGE/DEBIAN/conffiles"

DEB_NAME="sparq_${SPARQ_VERSION}_${SPARQ_ARCH}.deb"
DEB_OUT="dist/$DEB_NAME"

dpkg-deb --build --root-owner-group "$STAGE" "$DEB_OUT"

# sha256sum output format: "<hash>  <filename>\n" — match dpkg-sig / release-asset conventions.
(cd dist && sha256sum "$DEB_NAME" > "${DEB_NAME}.sha256")

echo "built: $DEB_OUT"
echo "sha:   dist/${DEB_NAME}.sha256"
