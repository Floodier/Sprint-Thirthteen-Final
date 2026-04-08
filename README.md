# Планировщик задач

## Выполненные задания со звёздочкой

- Поддержка правил повторения w (еженедельные) и m (ежемесячные)
- Поиск задач по тексту и точной дате
- Аутентификация с использованием JWT токенов
- Docker контейнеризация

## Локальный запуск

Создайте файл .env в корне проекта:

TODO_PORT=7540
TODO_PASSWORD=88888888
TODO_SECRET=cra-zy-mon-key
TODO_DBFILE=./scheduler.db

Запуск:

go mod download
go run main.go

Адрес в браузере: http://localhost:7540

Пароль для входа: 88888888

## Запуск тестов

Сначала запуск сервера.

В файле tests/settings.go установите:

var FullNextDate = true
var Search = true
var Token = ""

Команда: go test -v ./tests

## Docker

Сборка: docker build -t scheduler-app .

Запуск: docker run -d --name scheduler -p 7540:7540 -e TODO_PASSWORD=88888888 -e TODO_SECRET=cra-zy-mon-key -v scheduler-data:/app/data scheduler-app