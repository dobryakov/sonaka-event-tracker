# syntax=docker/dockerfile:1

FROM php:8.3-cli-bookworm
RUN docker-php-ext-install sockets
WORKDIR /app
COPY bin/send-event.php bin/send-event.php
ENTRYPOINT ["php", "bin/send-event.php"]
