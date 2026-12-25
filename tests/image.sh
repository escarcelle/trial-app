#!/usr/bin/env bash
# image.sh <image>: the image starts and greets.
set -euo pipefail
got=$(docker run --rm "$1" Ada)
[ "$got" = "Hello, Ada!" ] || { echo "got: $got"; exit 1; }
