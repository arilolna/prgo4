# prgo4 — Практична робота № 4: Device Registry API (Go, chi)

**Виконала:** Гільманова Орина Артемівна, КН-43

RESTful-сервіс для обліку IoT-пристроїв (датчики, шлюзи, контролери): реєстрація, перегляд, повне оновлення та видалення. Мова — Go, маршрутизатор — `go-chi/chi/v5`, сховище — потокобезпечне в пам'яті.

## Можливості
- CRUD для ресурсу `Device` (GET, POST, PUT, DELETE) із кодами `200`, `201`, `204`, `400`, `404`, `500`.
- Валідація вхідного JSON: обов'язкові `name`, `ip_address`, `type`; перевірка формату IP; `status` ∈ `online` | `offline` | `maintenance` (за замовчуванням `offline`).
- Ідентифікатори UUIDv4, заголовок `Location` у відповіді на POST.
- Сховище на `sync.RWMutex`; список відсортований за назвою.
- Middleware: `RequestID`, `RealIP`, власне структуроване логування (`log/slog`), `Recoverer`.
- Обмеження розміру тіла запиту (1 МБ), коректне завершення роботи за `Ctrl+C`.

## Структура
```
prgo4
├── cmd/server/main.go        точка входу, запуск і graceful shutdown
├── internal/
│   ├── model/device.go       модель Device, DeviceInput, валідація
│   ├── store/store.go        інтерфейс Store та реалізація Memory
│   ├── api/                  маршрути (router.go), обробники (handlers.go), JSON-відповіді
│   │   └── api_test.go       тести CRUD та валідації (httptest)
│   └── logging/logging.go    middleware логування запитів
├── go.mod
└── go.sum
```

## Запуск
```bash
go mod tidy              # за потреби завантажити залежності
go run ./cmd/server      # http://localhost:8080  (інша адреса: -addr :9090 або змінна ADDR)
go test ./...            # запуск тестів
```

## API
Базовий шлях: `/api/v1/devices`

| Метод | Ендпоінт | Опис | Коди |
|---|---|---|---|
| GET | `/api/v1/devices` | список пристроїв | 200 |
| POST | `/api/v1/devices` | зареєструвати пристрій | 201, 400 |
| GET | `/api/v1/devices/{id}` | пристрій за ID | 200, 404 |
| PUT | `/api/v1/devices/{id}` | повністю оновити | 200, 400, 404 |
| DELETE | `/api/v1/devices/{id}` | видалити | 204, 404 |
| GET | `/healthz` | перевірка працездатності | 200 |

### Модель Device
| Поле | Тип | Опис |
|---|---|---|
| id | string | UUIDv4, генерується сервером |
| name | string | назва пристрою |
| ip_address | string | IPv4/IPv6-адреса |
| type | string | тип (sensor, gateway, controller тощо) |
| status | string | `online`, `offline` або `maintenance` |
| updated_at | string | час останнього оновлення (UTC, RFC 3339) |

```json
{
  "id": "e3853a71-be6b-4b55-be82-667489ac4bf7",
  "name": "Temp-Sensor-01",
  "ip_address": "192.168.1.45",
  "type": "sensor",
  "status": "online",
  "updated_at": "2026-11-18T10:23:56Z"
}
```

## Приклади запитів

**Bash:**
```bash
curl -i -X POST localhost:8080/api/v1/devices -H 'Content-Type: application/json' \
  -d '{"name":"Temp-Sensor-01","ip_address":"192.168.1.45","type":"sensor","status":"online"}'
curl -i localhost:8080/api/v1/devices
curl -i -X PUT localhost:8080/api/v1/devices/<id> -H 'Content-Type: application/json' \
  -d '{"name":"Temp-Sensor-01","ip_address":"192.168.1.45","type":"sensor","status":"offline"}'
curl -i -X DELETE localhost:8080/api/v1/devices/<id>
```

**PowerShell:**
```powershell
$body = '{"name":"Temp-Sensor-01","ip_address":"192.168.1.45","type":"sensor","status":"online"}'
$id = (Invoke-RestMethod -Method Post -Uri http://localhost:8080/api/v1/devices -ContentType 'application/json' -Body $body).id
Invoke-RestMethod http://localhost:8080/api/v1/devices
Invoke-RestMethod http://localhost:8080/api/v1/devices/$id
Invoke-RestMethod -Method Delete http://localhost:8080/api/v1/devices/$id
```
