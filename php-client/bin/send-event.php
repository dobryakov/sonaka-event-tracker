<?php
declare(strict_types=1);

/**
 * Эталонная отправка одного события по UDP (JSON, UTF-8).
 *
 * Переменные окружения:
 *   EVENT_UDP_HOST — хост приёмника (в compose: имя сервиса ingest).
 *   EVENT_UDP_PORT — UDP-порт (число).
 *   EVENT_SYSTEM_NAME, EVENT_OBJECT_ID, EVENT_EVENT_NAME — обязательные поля контракта.
 *   EVENT_METADATA_JSON — JSON-объект метаданных (по умолчанию {}).
 *   EVENT_TIME — опционально, RFC 3339 (например 2026-04-13T12:00:00.000Z).
 */

function envOr(string $key, ?string $default = null): string {
    $v = getenv($key);
    if ($v === false || $v === '') {
        if ($default !== null) {
            return $default;
        }
        fwrite(STDERR, "Missing required env: {$key}\n");
        exit(1);
    }
    return $v;
}

$host = envOr('EVENT_UDP_HOST');
$port = (int) envOr('EVENT_UDP_PORT');

$payload = [
    'system_name' => envOr('EVENT_SYSTEM_NAME', 'demo-system'),
    'object_id' => envOr('EVENT_OBJECT_ID', 'object-1'),
    'event_name' => envOr('EVENT_EVENT_NAME', 'demo.event'),
    // Контракт: metadata — JSON-объект; в PHP пустой массив кодируется как [], не как {}.
    'metadata' => new \stdClass(),
];

$metaJson = getenv('EVENT_METADATA_JSON');
if ($metaJson !== false && $metaJson !== '') {
    $decoded = json_decode($metaJson, true, 512, JSON_THROW_ON_ERROR);
    if (!is_array($decoded)) {
        fwrite(STDERR, "EVENT_METADATA_JSON must decode to a JSON object\n");
        exit(1);
    }
    $payload['metadata'] = $decoded;
}

$eventTime = getenv('EVENT_TIME');
if ($eventTime !== false && $eventTime !== '') {
    $payload['event_time'] = $eventTime;
}

$json = json_encode($payload, JSON_UNESCAPED_UNICODE | JSON_THROW_ON_ERROR);
if ($json === false) {
    fwrite(STDERR, "Failed to encode JSON\n");
    exit(1);
}

$body = $json;
if (!mb_check_encoding($body, 'UTF-8')) {
    fwrite(STDERR, "Payload is not valid UTF-8\n");
    exit(1);
}

$sock = @socket_create(AF_INET, SOCK_DGRAM, SOL_UDP);
if ($sock === false) {
    fwrite(STDERR, 'socket_create failed: ' . socket_strerror(socket_last_error()) . "\n");
    exit(1);
}

$len = @socket_sendto($sock, $body, strlen($body), 0, $host, $port);
if ($len === false) {
    fwrite(STDERR, 'socket_sendto failed: ' . socket_strerror(socket_last_error($sock)) . "\n");
    socket_close($sock);
    exit(1);
}

socket_close($sock);
fwrite(STDOUT, "Sent {$len} bytes to udp://{$host}:{$port}\n");
