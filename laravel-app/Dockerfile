FROM php:8.3-cli AS base

ENV COMPOSER_ALLOW_SUPERUSER=1 \
    COMPOSER_HOME=/tmp/composer

RUN apt-get update \
 && apt-get install -y --no-install-recommends \
    git unzip libzip-dev libpng-dev libjpeg-dev libonig-dev \
    ca-certificates \
 && docker-php-ext-configure zip \
 && docker-php-ext-install pdo_mysql zip bcmath \
 && rm -rf /var/lib/apt/lists/*

COPY --from=composer:2 /usr/bin/composer /usr/bin/composer

WORKDIR /var/www/html

# Create Laravel skeleton during build
RUN composer create-project laravel/laravel /var/www/html "11.*" --no-interaction --prefer-dist \
 && rm -rf storage/logs/* \
 && bash -lc 'cat > .env <<EOF\nAPP_ENV=production\nAPP_DEBUG=false\nAPP_URL=http://localhost\nDB_CONNECTION=mysql\nDB_HOST=db\nDB_PORT=3306\nDB_DATABASE=upsdb\nDB_USERNAME=ups\nDB_PASSWORD=upspassword\nLOG_CHANNEL=daily\nEOF' \
 && chown www-data:www-data .env

# Copy our overlays (models, controllers, routes, migrations)
# Overlay our app files (routes, models, controllers, bootstrap)
COPY overlay/ ./

# Ensure directories are writable
RUN chown -R www-data:www-data storage bootstrap/cache \
 && chmod -R 775 storage bootstrap/cache

# Entry script to migrate and run server
COPY docker/entrypoint.sh /usr/local/bin/entrypoint.sh
RUN chmod +x /usr/local/bin/entrypoint.sh

USER www-data

EXPOSE 8000

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]

