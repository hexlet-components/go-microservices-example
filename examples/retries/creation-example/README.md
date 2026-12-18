# Повторное создание заявки

Выполните `mise trust`, `mise install` и `mise run test`. В _lost_response_test.go_ сервер сохраняет результат до потери ответа. Повторите запрос с прежним ключом и проверьте идентификатор заявки. Остановите PostgreSQL командой `mise daemons stop`.
