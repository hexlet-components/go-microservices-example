# Метрики микросервисов

```bash
mise trust
mise install
mise run test
```

Выполните `mise run start`. В Prometheus на `http://127.0.0.1:19128` дождитесь первой выборки `audit_dependency_calls_total`. Команда `curl -X POST http://127.0.0.1:8155/advance` переключает данные учебного сценария.

После работы выполните `mise daemons stop`.
