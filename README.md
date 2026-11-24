# dm

Программа принимает ответы: вопрос пользователь получает вне программы и вводит ответ в единственное поле. Сервер на Go хранит глобальный индекс текущего вопроса и сверяет ответ с `answers.json`; интерфейс на React вшит в бинарник через `go:embed`, поэтому на VPS нужны только бинарник и файл с ответами.

## Поведение

- Правильный ответ → индекс увеличивается, программа ждёт ответ на следующий вопрос.
- После правильного ответа на последний вопрос поле ввода скрывается.
- Неправильный ответ → под полем выводится «Неправильно».
- Верный ответ добавляется в список отгаданных под полем; список хранится на сервере и переживает перезагрузку страницы.
- Ввод приводится к нижнему регистру, пробелы в начале и в конце удаляются. Строки из `answers.json` сравниваются как есть, поэтому храните их в нижнем регистре.
- Индекс и список хранятся в памяти и сбрасываются при перезапуске.

## Структура

```
cmd/dm/            точка входа
internal/quiz/     глобальный индекс, загрузка answers.json и проверка ответа
internal/server/   HTTP-маршруты: JSON API + статика
web/               React-приложение (Vite); web/embed.go вшивает web/dist в бинарник
answers.json       правильные ответы
build.ps1          сборка под Linux
```

## API

- `GET /api/state` — текущее состояние: `{"hasMore": true|false, "solved": ["..."]}`
- `POST /api/answer` — тело `{"answer": "..."}`; возвращает `{"correct": true|false, "hasMore": true|false, "solved": ["..."]}`, где `hasMore=false` — вопросы закончились

## Разработка

Фронтенд с горячей перезагрузкой (порт 5173, `/api` проксируется на `:8080`):

```
go run ./cmd/dm                        # терминал 1
cd web && npm install && npm run dev   # терминал 2
```

`go run` требует собранного `web/dist` (он вшивается в бинарник) — один раз выполните `cd web && npm run build`.

## Сборка

```
.\build.ps1                 # bin/dm под linux/amd64
.\build.ps1 -GOOS windows   # bin/dm.exe для запуска локально
```

## Запуск на VPS

```
scp bin/dm answers.json user@host:/opt/dm/
ssh user@host 'chmod +x /opt/dm/dm && /opt/dm/dm -addr :8080'
```

Флаг `-answers /path/to/answers.json` указывает другой файл с ответами (по умолчанию `answers.json` в текущем каталоге). Пример systemd-юнита (`/etc/systemd/system/dm.service`):

```ini
[Unit]
Description=dm
After=network.target

[Service]
WorkingDirectory=/opt/dm
ExecStart=/opt/dm/dm -addr :8080
Restart=on-failure
User=dm

[Install]
WantedBy=multi-user.target
```

## Формат answers.json

```json
["париж", "42", "go"]
```

Массив строк; порядок задаёт порядок вопросов.
