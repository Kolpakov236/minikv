# MiniKV

Мини-распределённое key-value хранилище на Go: **шардирование** по хешу ключа,
**репликация** на N узлов, простой **health-check** и **fallback на реплику**
при отказе основной ноды. Балансировка запросов между узлами реализована
роутером, который проксирует клиентский трафик на нужный шард.

Только стандартная библиотека Go (`net/http`, `sync`, `encoding/json`,
`hash/fnv`) — внешних зависимостей нет.

## Архитектура

```
                    ┌──────────┐
   клиент  ───────▶ │  router  │  (шардирование, health-check, fallback)
                    └────┬─────┘
                 ┌───────┼───────┐
                 ▼       ▼       ▼
             ┌───────┐┌───────┐┌───────┐
             │ node1 ││ node2 ││ node3 │   storage-ноды (in-memory map)
             └───────┘└───────┘└───────┘

  запись ключа "foo": primary = hash("foo") % 3, replica = (primary+1) % 3
  PUT  → пишет в primary И replica
  GET  → читает с primary; если он недоступен (по health-check или "живым"
         запросом) — читает с replica
```

## Компоненты

- `internal/node` — storage-нода: `map[string]string` под `sync.RWMutex`,
  HTTP API `PUT/GET/DELETE /kv/{key}`, `GET /health`.
- `internal/router/ring.go` — шардирование: `fnv32a(key) % N` → primary,
  `(primary+1) % N` → replica.
- `internal/router/health.go` — health-checker: горутина с `time.Ticker`,
  пингует `/health` каждой ноды раз в N секунд, держит статус в потокобезопасной мапе.
- `internal/router/proxy.go` — запись в primary+replica, чтение с primary
  с fallback на replica (по кэшированному статусу и по факту живой ошибки запроса).
- `internal/router/server.go` — HTTP API роутера: `PUT/GET/DELETE /kv/{key}`,
  `GET /status` (debug: какие ноды живы).

## Запуск локально

```bash
go run ./cmd/node -id=node1 -addr=:8001 &
go run ./cmd/node -id=node2 -addr=:8002 &
go run ./cmd/node -id=node3 -addr=:8003 &
go run ./cmd/router -addr=:8000 -config=configs/nodes.json
```

```bash
curl -X PUT localhost:8000/kv/foo -d 'bar'
curl localhost:8000/kv/foo          # bar
curl localhost:8000/status          # какие ноды живы
```

Убейте один из `node*` процессов — `GET /kv/foo` продолжит отвечать (если
"foo" реплицирован на выжившую ноду), а в логах роутера появится запись о
переключении на реплику.

## Запуск через Docker

```bash
docker-compose up --build
```

```bash
curl -X PUT localhost:8000/kv/foo -d 'bar'
curl localhost:8000/kv/foo
docker-compose stop node1   # имитация отказа ноды
curl localhost:8000/kv/foo  # всё ещё отвечает, с реплики
docker-compose logs router  # видно fallback на реплику
```

## Тесты

```bash
go test ./... -race
```

## Что реализовано

- Шардирование по хешу ключа
- Репликация на N узлов (replication factor = 2: primary + 1 реплика)
- Health-check нод и fallback на реплику при отказе основной ноды
- Балансировка запросов между узлами через роутер

## Известные ограничения / stretch goals

- Простое `hash % N` вместо consistent hashing — при изменении числа нод
  переразбивает все ключи
- Нет метрик/графиков нагрузки на ноды
- Репликация синхронная и best-effort (без кворумов и WAL)
