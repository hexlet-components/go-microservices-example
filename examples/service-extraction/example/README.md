# Выделение микросервиса

```bash
mise trust
mise install
mise run test
```

Запустите два процесса с общей БД. Вызовите API и сохраните идентификатор заявки. Остановите проверки и прочитайте отчёт, сохранённый до остановки.

## Проверка через HTTP

Выполните команды в той же папке. При повторном запуске измените ключ запроса, если хотите создать новую заявку.

```bash
mise run start
token=$(mise exec -- .lab/audit -token)
curl -sS -X POST http://127.0.0.1:8080/audits \
  -H "Authorization: Bearer $token" \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: first' \
  -d '{"url":"http://127.0.0.1:8090/"}'
```

Скопируйте значение `audit_id` из ответа и подставьте его вместо `ID`.

```bash
curl -sS -H "Authorization: Bearer $token" http://127.0.0.1:8080/audits/ID/report
```

После работы остановите процессы командой `mise daemons stop`.
