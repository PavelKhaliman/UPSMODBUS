#!/bin/sh -eu

# Ensure vendor exists when using a fresh volume
if [ ! -f vendor/autoload.php ]; then
  composer install --no-dev --no-progress --prefer-dist --no-interaction || true
fi

# Storage permissions (idempotent)
mkdir -p storage/logs bootstrap/cache
chmod -R 775 storage bootstrap/cache || true

# Wait for DB before migrate
echo "[laravel] Waiting for database ${DB_HOST:-db}:${DB_PORT:-3306}..."
ATTEMPTS=0
until php -r 'try { new PDO("mysql:host='"${DB_HOST:-db}"';port='"${DB_PORT:-3306}"'","'"${DB_USERNAME:-root}"'","'"${DB_PASSWORD:-}"'"); echo "ok"; } catch (Throwable $e) { exit(1);}'; do
  ATTEMPTS=$((ATTEMPTS+1))
  if [ "$ATTEMPTS" -gt 30 ]; then
    echo "[laravel] DB wait timeout, continuing..."
    break
  fi
  sleep 2
done

# Clear caches so container env vars take effect
php artisan config:clear || true
php artisan route:clear || true

# Ensure no accidental fallback to sqlite
rm -f database/database.sqlite 2>/dev/null || true

# Run migrations (against MySQL from env vars)
php artisan migrate --force || true

# Start Laravel development server
exec php artisan serve --host=0.0.0.0 --port=8000

