#!/usr/bin/env bash
# Local dev loop with hot reload. Same topology as production (one process per cell + gateway),
# but plain processes instead of containers: Go reloads via air, the client via Vite HMR.
#   client (Vite :5173, HMR) --/api--> gateway (:8080) --> cell-<brand> (:8081..)
# Each cell has its own data dir (D03). Nothing is shared between cells.
set -euo pipefail
cd "$(dirname "$0")/.."
ROOT=$PWD
DEV=$ROOT/.dev
mkdir -p "$DEV"

# brand:port. Edit this list to run fewer cells.
CELLS_LIST=${DEV_CELLS:-"loreal:8081 esteelauder:8082 avon:8083"}

trap 'kill 0' EXIT INT TERM

prefix() { sed -u "s/^/[$1] /"; }

air_run() { # name, main package, extra env...
  local name=$1 pkg=$2; shift 2
  (cd "$ROOT/scc-backend" && env "$@" air \
    --root . --tmp_dir "$DEV/air/$name" \
    --build.cmd "go build -o $DEV/air/$name/bin ./cmd/$pkg" \
    --build.bin "$DEV/air/$name/bin" \
    --build.include_ext go,sql \
    --build.exclude_dir "tmp" \
    --misc.clean_on_exit true 2>&1 | prefix "$name") &
}

cells=""
for c in $CELLS_LIST; do
  brand=${c%%:*}; port=${c##*:}
  mkdir -p "$DEV/data/$brand"
  air_run "cell-$brand" server CELL_BRAND="$brand" PORT="$port" DATA_DIR="$DEV/data/$brand"
  cells+="${cells:+,}$brand=http://127.0.0.1:$port"
done

# SESSION_KEY is a fixed dev-only value so a gateway reload does not log you out. Not a secret.
air_run gateway gateway CELLS="$cells" PORT=8080 SESSION_KEY=dev-only-not-a-secret STATIC_DIR="$DEV/none"

(cd "$ROOT/scc-client" && bun run dev 2>&1 | prefix client) &

wait
