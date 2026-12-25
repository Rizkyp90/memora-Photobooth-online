#!/usr/bin/env sh
# Usage: ./scripts/backup.sh [output_dir]
# Creates a MySQL dump plus archives of both storage volumes.
# The stack must be running. Relative and absolute output paths are supported.
set -eu
OUT="${1:-backups}/$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$OUT"
OUT="$(cd "$OUT" && pwd)"

docker compose exec -T mysql sh -c 'mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" --single-transaction --routines "$MYSQL_DATABASE"' > "$OUT/database.sql"

for vol in photo_data asset_data; do
  docker run --rm -v "memora_${vol}:/src:ro" -v "$OUT:/out" alpine \
    tar czf "/out/${vol}.tar.gz" -C /src .
done
echo "Backup written to $OUT"
