# UPS Voltage Monitoring (Modbus TCP → MySQL → Grafana + Laravel API)

## Что входит
- Go `collector`: читает напряжение у 3 ИБП по Modbus TCP и пишет напрямую в MySQL (устойчиво к сбоям). При желании можно дублировать в Laravel API.
- MySQL: хранит измерения в таблице `voltages`.
- Grafana: визуализирует 3 линии (UPS1/UPS2/UPS3) с автообновлением.
- Laravel API (опционально): приём POST `/api/voltage` и выдача `GET /api/voltages`.

## Быстрый старт
1) Запустите стек Docker
```bash
docker compose build
docker compose up -d
```
2) Проверка
- Grafana: `http://localhost:3000` (admin/admin), дашборд «UPS Voltages»
- API здоровье: `http://localhost:8000/api/health`
- Данные API: `http://localhost:8000/api/voltages`

## Эмуляция Modbus (встроена)
Контейнер `modbus` (pymodbus) создаёт 3 устройства (Unit ID 1,2,3) и каждые 2 секунды меняет регистр Holding Register @0 на случайное значение 220.0–240.0 В (в хранилище ×10, то есть 2200–2400).
- Порт: 1502
- Период обновления можно менять переменной `UPDATE_PERIOD` у сервиса `modbus` в `docker-compose.yml`.

## Настройки
Файлы окружения в `env/`:
- `db.env` — MySQL (имя БД/пользователь/пароль)
- `laravel.env` — параметры Laravel
- `collector.env` — Modbus/БД/интервал/опциональный API

Пример `collector.env` (по умолчанию запись в БД):
```ini
MODBUS_HOST=modbus
MODBUS_PORT=1502
UPS_IDS=1,2,3
INTERVAL=5
API_URL=
DB_HOST=db
DB_PORT=3306
DB_NAME=upsdb
DB_USER=ups
DB_PASS=upspassword
```

## Переход на реальные ИБП
- Один IP (Modbus TCP):
  - В `collector.env` укажите `MODBUS_HOST=<IP_устройства>` и `MODBUS_PORT` (обычно 502), `UPS_IDS` — реальные Unit ID.
  - Отключите эмулятор при желании: `docker compose stop modbus`.
- Несколько IP: запустите несколько экземпляров `collector` (по одному на IP) с разными env-файлами.
- Modbus RTU (RS-485): используйте TCP↔RTU шлюз и подключайтесь как к Modbus TCP.

## База данных
Таблица `voltages`:
- id (PK)
- ups_id (int)
- voltage (float)
- timestamp (timestamp)

Проверка наполнения БД:
```bash
docker compose exec db mysql -uups -pupspassword -e "USE upsdb; SELECT COUNT(*) cnt FROM voltages; SELECT timestamp, ups_id, voltage FROM voltages ORDER BY timestamp DESC LIMIT 10;"
```

## Grafana
- Источник MySQL провиженится автоматически.
- Дашборд `UPS Voltages` показывает 3 серии (цвета: зелёный/синий/оранжевый), автообновление 5s.
- Если точек нет, в Explore выполните:
```sql
SELECT `timestamp` AS time, voltage AS value, CONCAT('UPS', ups_id) AS metric
FROM voltages
WHERE $__timeFilter(`timestamp`)
ORDER BY time;
```

## Laravel API (опционально)
- Приём POST `/api/voltage` в формате:
```json
{ "ups_id": 1, "voltage": 230.5, "timestamp": "2025-10-06T12:00:00Z" }
```
- Отдача последних значений: `GET /api/voltages`
- Чтобы коллектор слал и в API, укажите `API_URL=http://laravel:8000/api/voltage` в `collector.env`.

## Логи
- Коллектор: `./logs/collector/app.log`
- Laravel: `./logs/laravel/laravel-*.log`

## Полезные команды
```bash
# Полная пересборка
docker compose build --no-cache
# Запуск/рестарт отдельных сервисов
docker compose up -d modbus
docker compose up -d collector
docker compose restart grafana
# Логи
docker compose logs -f collector
docker compose logs -f laravel
# Миграции вручную
docker compose exec laravel php artisan migrate --force
```


