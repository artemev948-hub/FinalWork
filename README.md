# Планировщик задач

Итоговый проект курса Go-разработчик
Яндекс Практикума.

Проект представляет собой веб-приложение
для управления задачами.

## Основной функционал

- Добавление задач.
- Редактирование задач.
- Удаление задач.
- Отметка задач как выполненных.
- Поддержка повторяющихся задач.
- Хранение данных в SQLite.

## Выполненные задания со звёздочкой

- Настройка порта сервера через TODO_PORT.
- Настройка пути к БД через TODO_DBFILE.
- Расширенные правила повторения задач.
- Поиск задач.
- Аутентификация с использованием JWT.
- Создание и запуск Docker-образа.

## Запуск приложения

```bash
go run .
```

Адрес: http://localhost:7540

Переменные окружения: TODO_PORT, TODO_DBFILE,
TODO_PASSWORD.

## Запуск тестов

```bash
go test ./tests
```

Настройки в tests/settings.go:

- Port = 7540
- DBFile = "../scheduler.db"
- FullNextDate = true
- Search = true
- Token = ""

При включённой аутентификации указать
актуальный JWT-токен из cookie token.

## Docker

Сборка образа:

```bash
docker build -t scheduler .
```

Запуск в PowerShell (предварительно создать папку data):

```powershell
docker run -d --rm --name scheduler-container -p 127.0.0.1:7540:7540 -v "${PWD}\data:/data" -e TODO_PORT=7540 -e TODO_DBFILE=/data/scheduler.db scheduler
```

База данных хранится в папке data.