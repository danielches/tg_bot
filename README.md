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
  host: api.telegram.org
  token: "YOUR_BOT_TOKEN"
  request_timeout: 10s
  updates_timeout: 10s
  max_retries: 3
  retry_delay_base: 1s
  retry_delay_factor: 2

storage:
  sqlite_path: "data/sqlite.db"
  init_timeout: 10s
  query_timeout: 5s
  connection_lifetime: 30m
  max_open_conns: 10
  max_idle_conns: 5

consumer:
  batch_size: 100
  worker_count: 5
  poll_interval: 1s
  empty_poll_interval: 1m
  error_initial_delay: 100ms
  error_max_delay: 5s
  error_backoff_factor: 2
  event_process_timeout: 10s
  ack_timeout: 30s

server:
  shutdown_timeout: 10s

logger:
  level: "info"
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
