#!/usr/bin/env sh
# Usage: ./scripts/restore.sh backups/<timestamp>
# Restores the database dump and both storage volumes. Run with the stack up.
# The backup directory is replaced wholesale, so anything in the volumes is lost.
set -eu
DIR="${1:?Pass the backup directory}"
DIR="$(cd "$DIR" && pwd)"

docker compose exec -T mysql sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" "$MYSQL_DATABASE"' < "$DIR/database.sql"

for vol in photo_data asset_data; do
  docker run --rm -v "memora_${vol}:/dst" -v "$DIR:/in:ro" alpine \
    sh -c "find /dst -mindepth 1 -delete && tar xzf /in/${vol}.tar.gz -C /dst && chown -R 10001:10001 /dst"
done
docker compose restart backend
echo "Restore finished"
