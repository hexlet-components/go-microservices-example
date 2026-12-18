# Распределённая трассировка

```bash
mise trust
mise install
mise run test
```

Выполните `mise run start` и `mise run trace`. Откройте `http://127.0.0.1:16686/trace/<trace_id>` с идентификатором из ответа. Найдите вызов GetAudit, отправку из Outbox и запись отчёта. Один процесс Go исполняет четыре роли.

После работы остановите процессы командой `mise daemons stop`.
