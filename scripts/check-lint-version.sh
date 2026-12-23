#!/usr/bin/env bash
# Verify the golangci-lint version is pinned identically in its three sites,
# and that mise.lock locks that version.
#
# `make lint` and CI read the same .golangci.yml, so the rules cannot drift,
# but the linter *version* is pinned three times and Dependabot updates none:
# the gomod ecosystem cannot see a Makefile variable, the github-actions
# ecosystem bumps the action's `uses:` SHA, not its `version:` input, and no
# ecosystem reads mise.toml, which the hive Builder installs from. A one-sided
# bump would let them run different analyzers, so this check fails the moment
# the pins disagree (#469).

set -euo pipefail

MAKEFILE=Makefile
WORKFLOW=.github/workflows/ci.yml
MISE=mise.toml
LOCK=mise.lock

MAKE_VERSION=$(sed -nE 's/^GOLANGCI_LINT_VERSION[[:space:]]*:?=[[:space:]]*([^[:space:]]+).*/\1/p' "$MAKEFILE")

# The `version:` input in the `with:` block that follows the
# golangci-lint-action `uses:` line.
CI_VERSION=$(awk '
  /uses:[[:space:]]*golangci\/golangci-lint-action/ { in_step = 1; next }
  in_step && /^[[:space:]]*-[[:space:]]/            { in_step = 0 }
  in_step && /^[[:space:]]*version:/                { sub(/^[[:space:]]*version:[[:space:]]*/, ""); gsub(/["'\'']/, ""); print; exit }
' "$WORKFLOW")

# mise names versions without the leading "v"; add it to compare.
MISE_VERSION=$(sed -nE 's/^golangci-lint[[:space:]]*=[[:space:]]*"([^"]+)".*/v\1/p' "$MISE")
LOCK_VERSION=$(awk '
  /^\[\[tools\./ { in_tool = ($0 == "[[tools.golangci-lint]]") }
  in_tool && /^version = / { gsub(/^version = "|"$/, ""); print "v" $0; exit }
' "$LOCK")

if [ -z "$MAKE_VERSION" ] || [ -z "$CI_VERSION" ] || [ -z "$MISE_VERSION" ] || [ -z "$LOCK_VERSION" ]; then
  echo "✗ could not read the golangci-lint version from every site" >&2
  echo "    $MAKEFILE GOLANGCI_LINT_VERSION:          '${MAKE_VERSION}'" >&2
  echo "    $WORKFLOW golangci-lint-action version: '${CI_VERSION}'" >&2
  echo "    $MISE golangci-lint:                   '${MISE_VERSION}'" >&2
  echo "    $LOCK golangci-lint:                   '${LOCK_VERSION}'" >&2
  exit 1
fi

if [ "$MAKE_VERSION" != "$CI_VERSION" ] || [ "$MAKE_VERSION" != "$MISE_VERSION" ] ||
   [ "$MAKE_VERSION" != "$LOCK_VERSION" ]; then
  cat >&2 <<MSG
✗ golangci-lint version pins disagree; bump all to the same version, then run 'mise lock':

    $MAKEFILE GOLANGCI_LINT_VERSION:          $MAKE_VERSION
    $WORKFLOW golangci-lint-action version: $CI_VERSION
    $MISE golangci-lint:                   $MISE_VERSION
    $LOCK golangci-lint:                   $LOCK_VERSION
MSG
  exit 1
fi

echo "✓ golangci-lint pinned to $MAKE_VERSION in $MAKEFILE, $WORKFLOW, $MISE and $LOCK"
