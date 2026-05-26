# Search Trends Service

Backend-сервис на Go для подсчёта Top-N популярных поисковых запросов за последние 5 минут.

Репозиторий: https://github.com/stravenin/test-trends

Сервис читает события из RabbitMQ, валидирует и нормализует запросы, фильтрует stop-list и простую накрутку, хранит счётчики в памяти и отдаёт заранее подготовленный snapshot через API. Это важно для задания: чтений топа ожидается больше, чем входящих событий, поэтому API не пересчитывает статистику на каждый запрос.

## Быстрый запуск

```bash
docker compose up --build
```

Опционально можно создать `.env` из примера:

```bash
cp .env.example .env
```

После запуска доступны:

- API: `http://localhost:8080`
- RabbitMQ Management UI: `http://localhost:15672`, `guest` / `guest`
- PostgreSQL с хоста: `localhost:5433`, база `trends`, пользователь `trends`, пароль `trends`

Контейнеры называются `trends-app`, `rabbitmq`, `postgres`. Данные PostgreSQL лежат в named volume `postgres_data`.

## Проверка

Healthcheck:

```bash
curl "http://localhost:8080/healthz"
```

Отправить тестовые события:

```bash
go run ./cmd/publisher \
  --rabbit-url amqp://guest:guest@localhost:5672/ \
  --query "iphone 17" \
  --session-id "manual-session" \
  --ip-hash "sha256:manual" \
  --count 3
```

Получить топ:

```bash
curl "http://localhost:8080/api/v1/trends?limit=10"
```

Для нагрузки:

```bash
go run ./cmd/loadgen \
  --rabbit-url amqp://guest:guest@localhost:5672/ \
  --rate 1000 \
  --duration 60s
```

## HTTP API

### `GET /api/v1/trends`

Возвращает подготовленный snapshot топа.

Query params:

- `limit`: опционально, по умолчанию `10`, допустимо `1..100`

Пример ответа:

```json
{
  "generated_at": "2026-05-26T18:15:13.124624223Z",
  "limit": 10,
  "items": [
    {
      "query": "iphone 17",
      "count": 3
    }
  ]
}
```

Если `limit` не число, меньше `1` или больше `100`, сервис возвращает `400 Bad Request`.

### Stop-list

```bash
curl "http://localhost:8080/api/v1/stop-words"
curl -X POST "http://localhost:8080/api/v1/stop-words" \
  -H "Content-Type: application/json" \
  -d '{"word":"казино"}'
curl -X DELETE "http://localhost:8080/api/v1/stop-words/1"
```

Stop-list хранится в PostgreSQL и кэшируется в памяти. В hot path обработки событий сервис ходит только в in-memory cache. Сравнение выполняется как substring после нормализации.

## RabbitMQ contract

Смежный сервис поиска публикует события в RabbitMQ.

```text
exchange: search.events
exchange_type: topic
routing_key: search.query
queue: search.trends
dead_letter_exchange: search.events.dlx
dead_letter_queue: search.trends.dlq
```

Payload:

```json
{
  "event_id": "01HYR9PZ9ZK6Q7J6QW2ZK9F4E7",
  "query": "iphone 17 pro max",
  "timestamp": "2026-05-26T18:15:13.124624223Z",
  "session_id": "sess_abc123",
  "ip_hash": "sha256:8c9f4e",
  "user_id": "123456"
}
```

Обязательные поля: `event_id`, `query`, `timestamp`, `session_id`, `ip_hash`. `user_id` опционален, потому что поиском могут пользоваться неавторизованные пользователи.

`timestamp` должен быть в формате RFC3339/RFC3339Nano и не должен быть из будущего. При этом окно трендов считается по времени обработки события сервисом.

### Зачем нужны эти поля

| Поле | Зачем нужно                                                                                                                                                 |
|---|-------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `event_id` | Уникальный идентификатор события из внешнего контракта. В подсчёте топа напрямую не используется, но нужен для трассировки события. |
| `query` | Основная бизнес-сущность. После нормализации именно это значение попадает в счётчики и в итоговый top.                                                      |
| `timestamp` | Проверка корректности контракта и защита от явно некорректных событий из будущего. Но окно считается по processing time.                                    |
| `session_id` | Один из ключей anti-abuse. Ограничивает вклад одной сессии в один и тот же query.                                                                           |
| `ip_hash` | Дополнительный ключ anti-abuse. Помогает ограничивать накрутку, когда меняются сессии. Храним именно hash.                                   |
| `user_id` | Опциональный ключ anti-abuse для авторизованных пользователей. Если передан, ограничивает вклад одного пользователя в один query.                           |

### Invalid и DLQ

Невалидные сообщения получают `Nack(requeue=false)` и уходят в DLQ. Сообщение считается невалидным, если:

- тело не является валидным JSON;
- отсутствует `event_id`;
- отсутствует `query`;
- `query` пустой после нормализации;
- `query` длиннее 256 символов после нормализации;
- отсутствует `timestamp`;
- `timestamp` не парсится как RFC3339/RFC3339Nano;
- `timestamp` больше текущего времени;
- отсутствует `session_id`;
- отсутствует `ip_hash`.

Валидные, но отфильтрованные stop-list или anti-abuse сообщения подтверждаются через `Ack` и не отправляются в DLQ. Это не ошибка контракта, а бизнес-фильтрация.

## Нормализация

Перед подсчётом и перед добавлением stop-word строка нормализуется:

1. `trim spaces`
2. `lowercase`
3. схлопывание нескольких пробелов в один
4. проверка максимальной длины `256`

Пример:

```text
"  IPhone    17 PRO  " -> "iphone 17 pro"
```

## Архитектура и структуры данных

```text
RabbitMQ -> validation -> normalization -> stop-list cache
         -> anti-abuse -> in-memory sliding window
         -> periodic top snapshot -> HTTP API
```

Основные параметры по умолчанию:

- окно статистики: `300s`
- бакет: `5s`
- количество бакетов: `60`
- rebuild snapshot: каждые `2s`
- максимальный размер snapshot: `100`
- anti-abuse: `3` события на `query + session_id`, `5` на `query + user_id`, `20` на `query + ip_hash` за `30s`

### Почему in-memory sliding window

Сервису нужен топ только за последние 5 минут, а не историческая аналитика. Поэтому хранить каждое событие в БД и потом перечитывать его невыгодно: это добавляет лишнее чтение, задержку и нагрузку на БД.

Вместо этого сервис использует in-memory агрегатор:

```text
buckets      -> локальные счётчики по 5-секундным интервалам
globalCounts -> сумма всех активных бакетов за последние 5 минут
topSnapshot  -> заранее подготовленный Top-N для быстрого HTTP API
```

### Buckets

Окно 5 минут разбито на 60 бакетов по 5 секунд. Каждый бакет хранит счётчики запросов только за свой интервал:

```go
type Bucket struct {
    StartUnix int64
    Counts    map[string]int64
}
```

`StartUnix` нужен, потому что бакеты переиспользуются по кругу. Когда слот массива начинает соответствовать новому временному интервалу, старые значения этого бакета вычитаются из `globalCounts`, после чего бакет очищается.

### globalCounts

`globalCounts` хранит точную сумму по всем активным бакетам:

```text
query -> count за последние 5 минут
```

Это нужно, чтобы не суммировать все бакеты при каждой сборке топа.

### topSnapshot

HTTP API не строит топ на каждый запрос. Раз в 2 секунды сервис:

1. берёт lock;
2. очищает устаревшие бакеты;
3. копирует `globalCounts`;
4. отпускает lock;
5. строит Top-K без lock;
6. атомарно заменяет snapshot.

После этого `GET /api/v1/trends` просто читает готовый snapshot и возвращает первые `limit` элементов.

### Concurrency

Агрегатор использует один `sync.Mutex` для защиты `buckets` и `globalCounts`. Это осознанный компромисс: реализация проще, меньше риск race condition, а тяжёлая часть сборки Top-K выполняется без lock. Горизонтальное шардирование агрегатора оставлено как возможное развитие.

## Stop-list

Stop-list реализован как динамический список нежелательных слов.

Хранение:

```sql
CREATE TABLE IF NOT EXISTS stop_words (
    id BIGSERIAL PRIMARY KEY,
    word VARCHAR(256) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

PostgreSQL нужен только для сохранения stop-list между рестартами. В обработке поисковых событий используется in-memory cache, загруженный из PostgreSQL.

Правило matching:

```text
substring match после нормализации
```

Если в stop-list есть `казино`, то будут скрыты `казино`, `онлайн казино`, `лучшее казино`.

Если слово было добавлено в stop-list уже после попадания query в статистику, query исчезнет из API после следующей сборки `topSnapshot`. Физически удалять этот query из всех бакетов сразу не требуется: старые значения естественно выйдут из окна максимум за 5 минут.

## Anti-abuse

Anti-abuse — это не полноценная антифрод-система, а простая эвристика для защиты виджета от очевидной накрутки одинаковыми запросами.

Для каждого валидного события строятся ключи:

```text
normalized_query + session_id
normalized_query + ip_hash
normalized_query + user_id, если user_id передан
```

Лимиты:

```text
query + session_id: максимум 3 учтённых события за 30 секунд
query + user_id:    максимум 5 учтённых событий за 30 секунд
query + ip_hash:    максимум 20 учтённых событий за 30 секунд
```

Если хотя бы один ключ достиг своего лимита, событие не добавляется в агрегатор. Оно считается валидным, подтверждается через RabbitMQ `Ack` и увеличивает метрику `trends_events_filtered_abuse_total`.

IP-лимит мягче, потому что один IP может соответствовать нескольким реальным пользователям за NAT, в офисе, общественном Wi-Fi или мобильной сети.

## PostgreSQL и ORM

ORM не используется. Для БД есть одна таблица и несколько явных операций через `database/sql` + `pgx`.

Причины:

- БД не является центром системы, она хранит только stop-list;
- модель данных простая;
- hot path обработки поисковых событий не обращается к БД.

Миграции применяются приложением при старте через `goose`.

## Выявленные продуктовые вопросы

### 1. Top считается по processing time

В payload есть `timestamp`, но окно считается по времени обработки события сервисом.

Причина: так проще и надёжнее для текущего сервиса. Не нужно вводить watermarks, allowed lateness и правила обработки сильно опоздавших событий.

Компромисс: если сообщение задержалось в RabbitMQ, оно попадёт в окно по времени обработки, а не по реальному времени поиска.

### 2. Exact counters вместо Count-Min Sketch

Сервис использует точные счётчики в `map[string]int64`, а не вероятностные структуры.

Причина: для тестового задания важны понятность, тестируемость и объяснимость результата. Count-Min Sketch экономит память, но даёт approximate count и сам по себе не умеет возвращать Top-N без дополнительной структуры кандидатов.

Компромисс: память растёт с количеством уникальных query за последние 5 минут.

### 3. Snapshot вместо пересчёта на каждый HTTP-запрос

API отдаёт заранее подготовленный snapshot, а не строит топ на каждый запрос.

Причина: чтений топа ожидается больше, чем входящих событий. Пересчёт на каждый запрос сделал бы read path дорогим.

Компромисс: ответ API может отставать от последних событий максимум примерно на интервал пересборки snapshot — 2 секунды.

### 4. Single mutex вместо шардирования

Состояние агрегатора защищено одним mutex.

Причина: проще реализовать и проверить корректность. Top-K строится без lock, под lock остаются только ротация бакетов и копирование `globalCounts`.

Компромисс: при очень высокой кардинальности `globalCounts` копирование может кратковременно блокировать `Add`. Возможное развитие — sharded aggregator по `hash(query)`.

### 5. PostgreSQL только для stop-list

Поисковая статистика хранится только in-memory и после рестарта стартует пустой. Это соответствует требованию, что сервис по умолчанию не содержит поисковых данных.

PostgreSQL хранит только конфигурационное состояние stop-list. Это позволяет изменять stop-list через API и не терять его после рестарта.

### 6. Stop-list — substring match

Substring match выбран, чтобы одно слово могло скрыть не только точный запрос, но и фразы с этим словом.

Компромисс: возможны ложные срабатывания, если stop-word является частью нормального слова или фразы.

### 7. Anti-abuse — эвристика

В постановке указана проблема аномальных всплесков одинаковых запросов. Полноценный антифрод не реализуется, вместо этого используется per-source cap по `session_id`, `user_id` и `ip_hash`.

Компромисс: часть реальных повторных запросов может быть отфильтрована, но виджет защищён от простейшей накрутки одним источником.

### 8. Invalid vs filtered

Невалидные сообщения — это нарушение контракта, они уходят в DLQ.

Stop-list и anti-abuse — это бизнес-фильтры. Такие сообщения валидны, подтверждаются через `Ack`, но не влияют на топ.

## Metrics

Prometheus endpoint:

```bash
curl "http://localhost:8080/metrics"
```

Основные метрики:

- `trends_events_total`
- `trends_events_processed_total`
- `trends_events_invalid_total`
- `trends_events_filtered_stopword_total`
- `trends_events_filtered_abuse_total`
- `trends_unique_queries`
- `trends_snapshot_rebuild_duration_seconds`
- `trends_http_requests_total`
- `trends_http_request_duration_seconds`
- `trends_rabbitmq_messages_acked_total`
- `trends_rabbitmq_messages_nacked_total`
- `trends_rabbitmq_reconnects_total`

## Разработка

```bash
make fmt
make test
make vet
```

Полная проверка:

```bash
make check
docker compose up --build
```
