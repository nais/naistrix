#!/usr/bin/env bash
#MISE description="Apply go fix and format all Go code using gofumpt"
#MISE depends=["gofix"]
set -euo pipefail

go tool mvdan.cc/gofumpt -w ./
