#!/bin/sh
set -eu
python3 scripts/jpeg-toolchain.py
exec python3 scripts/package.py app
