<div align="center">

<a href="https://hexlet.io/?utm_source=github&utm_medium=link&utm_campaign=go-microservices-example">
    <picture>
        <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/Hexlet/brand-assets/master/images/svg/hexlet_wordmark_white_rus.svg">
        <img src="https://raw.githubusercontent.com/Hexlet/brand-assets/master/images/svg/hexlet_wordmark_primary_rus.svg" alt="Хекслет" height="64">
    </picture>
</a>

# Микросервисы на Go

[![Tests](https://github.com/hexlet-components/go-microservices-example/actions/workflows/test.yml/badge.svg)](https://github.com/hexlet-components/go-microservices-example/actions/workflows/test.yml)

</div>

Проект создаёт и поддерживает команда [Хекслета](https://hexlet.io/?utm_source=github&utm_medium=link&utm_campaign=go-microservices-example), образовательного проекта.

В примерах к курсу «Микросервисы на Go» мы разрабатываем приложение для аудита веб-страниц. Клиент отправляет адрес страницы и получает отчёт о том, каких заголовков безопасности не хватает в HTTP-ответе. В монолите всю работу выполняет один процесс. Затем мы разделяем приём заявок, проверку страниц и подготовку отчётов между сервисами.

Каждый [пример из курса](#примеры-по-порядку-курса) можно запустить отдельно. В примере про Saga магазин снимает резерв товара, если покупателю отказали в оплате.

## Запуск

Для Linux или macOS понадобятся Git, Bash, curl, tar, shasum и [mise](https://mise.jdx.dev/). В CI мы используем mise версии `2026.12.10`. Версии Go и других инструментов для каждого примера заданы в его _mise.toml_.

Склонируйте репозиторий и запустите тесты монолита. Перед командой `mise trust` просмотрите _mise.toml_ в папке примера.

```bash
git clone https://github.com/hexlet-components/go-microservices-example.git
cd go-microservices-example/examples/basic-application/example
mise trust
mise install
mise run test
```

После тестов PostgreSQL продолжает работать. Запустите учебный сайт и API, затем проверьте, какой отчёт получит клиент.

```bash
mise run start
mise run smoke
```

Команда `mise run smoke` отправляет заявку в API и читает отчёт. Проверка проходит, если в отчёте указаны два отсутствующих заголовка, `Content-Security-Policy` и `X-Content-Type-Options`. Чтобы увидеть ответ API, [повторите запросы вручную через curl](examples/basic-application/example/README.md#проверка-через-http).

Перед переходом к другому примеру остановите процессы в той же папке. Сделайте это и в случае ошибки, чтобы освободить порты.

```bash
mise daemons stop
```

## Примеры по порядку курса

Выберите пример и откройте его _README.md_. В локальной копии перейдите в папку этого примера, выполните `mise trust`, `mise install` и `mise run test`. В последнем столбце указано, какие процессы запускает `mise run start`. Если ячейка пуста, у примера нет этой команды.

### От монолита к микросервисам

| Урок | Пример | Что запускает `mise run start` |
| --- | --- | --- |
| 2 | [Монолитное приложение](examples/basic-application/example/) | PostgreSQL, сайт, API |
| 3 | [Модульный монолит](examples/modular-monolith/example/) | |
| 4 | [Границы микросервисов](examples/service-boundaries/example/) | |
| 5 | [Контракты взаимодействия](examples/service-communication/example/) | |
| 6 | [Выделение микросервиса](examples/service-extraction/example/) | PostgreSQL, сайт, `checks`, API |
| 7 | [Владение данными](examples/data-ownership/example/) | PostgreSQL |
| 8 | [Конфигурация и запуск микросервисов](examples/service-configuration/example/) | PostgreSQL, сайт, `checks`, API |
| 9 | [Логирование в микросервисах](examples/service-logging/example/) | |

### Отказы и обмен запросами

| Урок | Пример | Что запускает `mise run start` |
| --- | --- | --- |
| 10 | [Частичные отказы](examples/partial-failures/example/) | |
| 11 | [Повторные запросы](examples/retries/example/) | |
| 11 | [Повтор создания заявки](examples/retries/creation-example/) | PostgreSQL |
| 12 | [Изоляция отказов](examples/fault-isolation/example/) | |
| 13 | [Protocol Buffers](examples/protocol-buffers/example/) | |
| 14 | [gRPC](examples/synchronous-communication/example/) | |

### События и обработка сообщений

| Урок | Пример | Что запускает `mise run start` |
| --- | --- | --- |
| 15 | [Команды и события](examples/commands-and-events/example/) | |
| 16 | [Знакомство с Apache Kafka](examples/apache-kafka/example/) | Kafka |
| 17 | [Событийная архитектура](examples/asynchronous-communication/example/) | PostgreSQL, Kafka, сайт, `checks`, `reports`, API |
| 18 | [Параллельная обработка сообщений](examples/message-processing/example/) | PostgreSQL, Kafka, сайт, `checks`, `reports`, API |
| 19 | [Сохранение прогресса обработки](examples/consumer-offsets/example/) | Kafka |
| 20 | [Повторная доставка сообщений](examples/idempotent-consumer/example/) | PostgreSQL, Kafka |
| 21 | [Transactional Outbox](examples/data-and-events/example/) | PostgreSQL, Kafka |
| 22 | [Ошибки обработки сообщений](examples/message-failures/example/) | Kafka |
| 23 | [Saga](examples/saga/example/) | |

### Метрики и трассировка

| Урок | Пример | Что запускает `mise run start` |
| --- | --- | --- |
| 24 | [Метрики микросервисов](examples/service-telemetry/example/) | приложение, Prometheus |
| 25 | [Знакомство с OpenTelemetry](examples/opentelemetry/example/) | Jaeger |
| 26 | [Распределённая трассировка](examples/distributed-tracing/example/) | PostgreSQL, Kafka, Jaeger |

### Доступ к сервисам, тестирование и выпуск изменений

| Урок | Пример | Что запускает `mise run start` |
| --- | --- | --- |
| 27 | [API Gateway](examples/api-gateway/example/) | |
| 28 | [Безопасность микросервисов](examples/service-security/example/) | |
| 29 | [Совместимость сервисов](examples/contract-evolution/example/) | |
| 30 | [Изменение схемы данных](examples/database-evolution/example/) | PostgreSQL |
| 31 | [Тестирование микросервисной системы](examples/microservice-testing/examples/) | PostgreSQL, Kafka |
| 32 | [Жизненный цикл микросервиса](examples/service-lifecycle/example/) | PostgreSQL, Kafka |
| 33 | [Независимый выпуск изменений](examples/independent-release/example/) | PostgreSQL, Kafka |

[Исходники и архивы для предыдущей редакции курса](https://github.com/hexlet-components/go-microservices-example/releases/tag/course-2026-11-22) доступны в выпуске от 22 ноября 2026 года.

## Фоновые процессы и данные

В папке примера выполните `mise daemons ls`, чтобы увидеть состояние процессов, или `mise daemons logs`, чтобы прочитать журналы. После остановки данные остаются в папке _.lab_ этого примера.

Примеры используют одни и те же порты. PostgreSQL слушает порт `57438` и обслуживает базы `requests`, `checks` и `reports`. У каждой базы своя роль. Клиенты Kafka подключаются к порту `19092`. Используйте пароли и ключи из примеров только для локальной работы с учебными данными.

## Проверки

Остановите фоновые процессы и просмотрите файлы _mise.toml_. Следующая команда разрешает mise выполнять задачи во всех папках репозитория. Запустите её из каталога _go-microservices-example_.

```bash
MISE_TRUSTED_CONFIG_PATHS="$PWD" bash scripts/ci.sh
```

Скрипт устанавливает инструменты, проверяет форматирование кода и запускает тесты с детектором гонок Go. В каталогах с _go.mod_ он также выполняет `go vet ./...`.

Примеры без фоновых процессов скрипт проверяет по два одновременно. Остальные он проверяет по очереди. После тестов каждого такого примера скрипт запускает `mise run start` и `mise run smoke`, затем останавливает процессы.
