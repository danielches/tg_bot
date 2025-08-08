# Telegram Bot for Link Management

Бот позволяет пользователям сохранять ссылки и получать случайные сохранённые ссылки с возможностью удаления после выдачи.

## Особенности
- 📥 Сохранение веб-ссылок
- 🎲 Получение случайной ссылки (`/rnd`)
- 🛠️ Управление данными при изменениях в чате:
    - Удаление всех данных чата при исключении бота
    - Удаление данных пользователя при его выходе
- 🔁 Устойчивость к ошибкам:
    - Повторные запросы к Telegram API
    - Таймауты подключений
- 📝 Логирование событий
- 💾 SQLite хранилище

## Сборка и запуск
### Общие требования
- Установленный [Go 1.16+](https://go.dev/dl/)
- Установленный [SQLite3](https://sqlite.org)
### Сборка на Windows
1. Клонируйте репозиторий:
```bash
  git clone https://github.com/danielches/tg_bot.git
```
2. Установите зависимости Go:
```bash
  go mod download
```
3. Создайте файл конфигурации config.yaml (пример ниже)
### `config.yaml`
```yaml
telegram:
  host: "api.telegram.org"
  token: "YOUR_TELEGRAM_BOT_TOKEN"
  request_timeout: "15s"
  updates_timeout: "45s"
  max_retries: 5
  retry_delay_base: "2s"
  retry_delay_factor: 1.5

storage:
  sqlite_path: "data/sqlite/storage.db"
  init_timeout: "10s"
  query_timeout: "5s"
  connection_lifetime: "10m"
  max_open_conns: 20
  max_idle_conns: 10

consumer:
  batch_size: 100
  worker_count: 15
  poll_interval: "500ms"
  empty_poll_interval: "3s"
  error_initial_delay: "500ms"
  error_max_delay: "1m"
  error_backoff_factor: 1.8
  event_process_timeout: "15s"
  ack_timeout: "3s"

server:
  shutdown_timeout: "20s"

logger:
  level: "info" # debug, info, warn, error
```
4. Соберите проект:
```bash
  mkdir data/sqlite
```
```bash
  go build -o tg_bot.exe
```
### Запуск на Windows
```bash
  .\tg_bot.exe
```

## Команды
- /start - Приветствие
- /help - Помощь
- /rnd - Получить случайную ссылку
- Отправьте ссылку - Сохранить её

## Примеры использования
### Сохранение ссылки
Пользователь:
```text
https://example.com
```
Бот:
```text
Saved! 👌
```
Пользователь:
```text
https://example.com
```
### Получение случайной ссылки
Пользователь:
```text
/rnd
```
Бот:
```text
https://example.com
```
## Архитектура
```text
.
├── clients
│   └── telegram       
│       ├── telegram.go         # Клиент Telegram API
│       └── types.go            # Типы для Telegram API
├── config              
│   └── config.go               # Конфигурация приложения
├── consumer                
│   ├── event_consumer
│   │   └── event_consumer.go   # Обработчик событий
│   └── consumer.go             # Интерфейс обработчика событий
├── events  
│   ├── telegram 
│   │   ├── commands.go         # Команды
│   │   ├── messages.go         # Сообщения   
│   │   └── telegram.go         # Система событий
│   └── type.go                 # Интерфейс, события, типы
├── lib
│   └── e 
│       └── e.go                # Утилиты обработки ошибок
├── logger
│   └── logger.go               # Логирование
├── storage
│   ├── sqlite 
│   │   └── sqlite.go           # Реализация хранилища
│   └── storage.go              # Интерфейс хранилища
├── go.mod                      # Зависимости проекта
└── main.go                     # Точка входа
```
## Документация компонентов
1. Клиент Telegram (clients/telegram)
```go
// Создание клиента
client := New(host, token, config)

// Получение обновлений
updates, err := client.Updates(offset, limit)

// Отправка сообщения
err := client.SendMessage(chatID, text)
```
2. Обработчик событий (events/telegram)
```go
// Обработка команд:
func (p *Processor) doCmd(ctx context.Context, text string, chatID int, username string) error

// Типы событий:
// - Message: Текстовые сообщения
// - BotAdded/BotRemoved: Изменение статуса бота
// - UserAdded/UserRemoved: Изменение участников чата
```
3. Хранилище SQLite (storage/sqlite)
```go
// Сохранение страницы
err := storage.Save(ctx, page)

// Получение случайной страницы
page, err := storage.PickRandom(ctx, username, chatID)

// Удаление данных:
err := storage.RemoveAllForChat(ctx, chatID)     // Все данные чата
err := storage.RemoveAllForUserInChat(...)       // Данные пользователя
```
4. Обработчик событий (consumer)
```go
// Запуск потребителя:
consumer.Start(ctx) 

// Особенности:
// - Пакетная обработка событий
// - Экспоненциальная задержка при ошибках
// - Подтверждение обработки событий (ACK)
```
## Особенности реализации
### Устойчивость к ошибкам:
- Повторные запросы к API Telegram
- Экспоненциальная задержка между повторами
- Ограничение максимального времени ожидания
### Безопасное завершение:
- Обработка сигналов SIGINT/SIGTERM
- Graceful shutdown с таймаутом
- Эффективная работа с БД:
- Пулы соединений
- Таймауты запросов
- Оптимизированные запросы
### Масштабируемость:
- Пакетная обработка событий
- Настраиваемое количество воркеров
- Асинхронная модель
