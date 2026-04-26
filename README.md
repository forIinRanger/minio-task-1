# Базовые операции с MinIO

## Подготовка окружения

### Требования

- Go 1.22+
- Docker и Docker Compose
- `curl` (для проверки healthcheck)

### Запуск MinIO

```bash
docker compose up -d
```

После запуска доступны:
- **S3 API**: `http://localhost:9000` — сюда подключается ваш код
- **Web Console**: `http://localhost:9001` — UI для просмотра bucket'ов  
  Логин: `minioadmin` / `minioadmin`

Проверить, что MinIO живой:

```bash
curl http://localhost:9000/minio/health/live
```

Остановить:

```bash
docker compose down
```

## Структура проекта

```
.
├── docker-compose.yml          # MinIO в контейнере
├── go.mod                      
├── src/
│   └── solution.go             # ваш код пишется тут
├── tests/
│   └── solution_test.go        # тесты (можно читать, но не менять)
└── .github/
```

## Задание

В файле `src/solution.go` реализуйте 6 функций. Все они помечены `TODO` и сейчас просто паникуют.

### 1. `NewClient`

Создаёт клиент MinIO. Используйте `minio.New` с `minio.Options`. В качестве provider'а credentials — `credentials.NewStaticV4`.

### 2. `CreateBucket`

Создаёт bucket. Если bucket уже существует — это **не ошибка**: проверьте через `client.BucketExists` перед созданием.

### 3. `UploadFile` 

Загружает локальный файл в bucket. Используйте `client.FPutObject`. Если `contentType` пустой — передавайте пустую строку, MinIO определит сам.

### 4. `ListObjects` 

Возвращает список имён объектов в bucket. `client.ListObjects` возвращает канал — итерируйтесь по нему циклом `for ... range`.

> **Важно:** для пустого bucket возвращайте `[]string{}`, а не `nil`.

### 5. `DownloadFile` 

Скачивает объект и сохраняет в локальный файл. Используйте `client.FGetObject`.

### 6. `DeleteObject` 

Удаляет объект из bucket. Используйте `client.RemoveObject` с `minio.RemoveObjectOptions{}`.

## Запуск тестов локально

Перед запуском убедитесь, что MinIO запущен (`docker compose up -d`).

```bash
# Все тесты
go test -v ./tests/

# Один конкретный тест
go test -v -run TestCreateBucket ./tests/
```
Тесты запускаются автоматически после каждого `git push` в ветку `main`. Результат смотрите во вкладке **Actions** вашего репозитория.

Удачи!
