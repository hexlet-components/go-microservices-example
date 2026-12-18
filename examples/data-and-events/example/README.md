# Transactional Outbox

```bash
mise trust
mise install
mise run test
```

Сравните сбой до отправки и остановку после подтверждения брокера. При повторной отправке событие получает прежний `event_id`.

После работы остановите процессы командой `mise daemons stop`.
