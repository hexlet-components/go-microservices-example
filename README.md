# Микросервисы на Go

В курсе мы проверяем одну страницу учебного сайта. Сначала приложение обрабатывает заявку в одном процессе. Затем сервисы обмениваются запросами и событиями, а клиент читает готовый отчёт. Для Saga используем отдельный пример заказа в магазине.

Каждая ссылка ниже ведёт к варианту для одного урока. Нужную папку можно открыть сразу. Для предыдущей редакции курса доступны [исходники и архивы из выпуска от 22 ноября](https://github.com/hexlet-components/go-microservices-example/releases/tag/course-2026-11-22).

## Запуск

Понадобятся [mise](https://mise.jdx.dev/) версии 2026.12.10, Bash, curl, tar и shasum на Linux или macOS. Склонируйте репозиторий. Если вы скачали архив отдельного урока, откройте распакованную папку с файлом _mise.toml_.

```bash
cd examples/basic-application/example
mise trust
mise install
mise run test
```

В примерах с фоновыми процессами команда `mise run start` готовит данные и запускает приложение или его зависимости. В файле _mise.toml_ этих примеров включена экспериментальная поддержка daemons. Команда `mise daemons ls` показывает процессы, а `mise daemons logs` выводит журналы. Перед переходом к другому уроку выполните `mise daemons stop` в текущей папке, чтобы освободить порты. Данные сохранятся в _.lab_ этого примера.

Базы requests, checks и reports работают в одном экземпляре PostgreSQL на порту 57438. У каждой своя роль. Kafka слушает порт 19092. При первом запуске скрипт скачивает нужные инструменты, сверяет контрольные суммы и сохраняет дистрибутивы в кеше пользователя. Пароли и ключи из примеров подходят только для локальной работы с учебными данными.

## Примеры по порядку курса

1. Введение. Здесь собраны ссылки на примеры из остальных уроков.
2. [Монолитное приложение](examples/basic-application/example/)
3. [Модульный монолит](examples/modular-monolith/example/)
4. [Границы микросервисов](examples/service-boundaries/example/)
5. [Контракты взаимодействия](examples/service-communication/example/)
6. [Выделение микросервиса](examples/service-extraction/example/)
7. [Владение данными](examples/data-ownership/example/)
8. [Конфигурация и запуск микросервисов](examples/service-configuration/example/)
9. [Логирование в микросервисах](examples/service-logging/example/)
10. [Частичные отказы](examples/partial-failures/example/)
11. [Повторные запросы](examples/retries/example/) и [повтор создания заявки](examples/retries/creation-example/)
12. [Изоляция отказов](examples/fault-isolation/example/)
13. [Protocol Buffers](examples/protocol-buffers/example/)
14. [gRPC](examples/synchronous-communication/example/)
15. [Команды и события](examples/commands-and-events/example/)
16. [Знакомство с Apache Kafka](examples/apache-kafka/example/)
17. [Событийная архитектура](examples/asynchronous-communication/example/)
18. [Параллельная обработка сообщений](examples/message-processing/example/)
19. [Сохранение прогресса обработки](examples/consumer-offsets/example/)
20. [Повторная доставка сообщений](examples/idempotent-consumer/example/)
21. [Transactional Outbox](examples/data-and-events/example/)
22. [Ошибки обработки сообщений](examples/message-failures/example/)
23. [Saga](examples/saga/example/)
24. [Метрики микросервисов](examples/service-telemetry/example/)
25. [Знакомство с OpenTelemetry](examples/opentelemetry/example/)
26. [Распределённая трассировка](examples/distributed-tracing/example/)
27. [API Gateway](examples/api-gateway/example/)
28. [Безопасность микросервисов](examples/service-security/example/)
29. [Совместимость сервисов](examples/contract-evolution/example/)
30. [Изменение схемы данных](examples/database-evolution/example/)
31. [Тестирование микросервисной системы](examples/microservice-testing/examples/)
32. [Жизненный цикл микросервиса](examples/service-lifecycle/example/)
33. [Независимый выпуск изменений](examples/independent-release/example/)

## Проверка всех примеров

Из корня репозитория запустите `bash scripts/ci.sh`. Для общей проверки дополнительно нужны Python 3.9 или новее и jq. Скрипт использует папку урока о событийной архитектуре для запуска PostgreSQL и Kafka. Выполняйте проверку при остановленных примерах.

Команда `python3 scripts/package.py` собирает архивы по списку из _archives.json_ и записывает контрольные суммы в _dist/SHA256SUMS_. У урока о повторных запросах два архива. Данные БД, локальные сертификаты и загруженные инструменты в архивы не попадают.
