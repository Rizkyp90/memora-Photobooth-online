#!/usr/bin/env sh
# Usage: ./scripts/restore.sh backups/<timestamp>
# Restores the database dump and both storage volumes. Run with the stack up.
set -eu
DIR="${1:?Pass the backup directory}"

docker compose exec -T mysql sh -c 'mysql -uroot -p"$MYSQL_ROOT_PASSWORD" "$MYSQL_DATABASE"' < "$DIR/database.sql"

for vol in photo_data asset_data; do
  docker run --rm -v "memora_${vol}:/dst" -v "$(pwd)/$DIR:/in:ro" alpine \
    sh -c "rm -rf /dst/* && tar xzf /in/${vol}.tar.gz -C /dst && chown -R 10001:10001 /dst"
done
docker compose restart backend
echo "Restore finished"
