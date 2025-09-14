# GophKeeper Client

CLI-клиент для безопасного менеджера паролей GophKeeper с поддержкой интерактивного режима и выполнения одиночных команд.

Клиент обеспечивает шифрование данных на стороне пользователя перед отправкой на сервер, поддерживает работу с логинами/паролями, банковскими картами, текстовыми заметками и бинарными файлами. Все операции выполняются через защищённое gRPC соединение с автоматической аутентификацией и управлением сессиями.

## Для разработчиков

### Установка зависимостей
```bash
go mod download
```

### Сборка с версионной информацией
```bash
# Сборка с автоматическими версионными флагами
make build
# или
go build -ldflags "-X main.buildVersion=$(git describe --tags --always --dirty) -X main.buildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ) -X main.buildCommit=$(git rev-parse --short HEAD)" -o gophkeeper ./cmd

# Установка в GOPATH
make install
```

### Тестирование
```bash
# Юнит-тесты
make test
go test ./...

# Линтинг
make lint
golangci-lint run
```

### Запуск в режиме разработки
```bash
# Запуск с аргументами
make run ARGS="register"
# или
go run ./cmd register

# Интерактивный режим
make run
go run ./cmd
```

### Переменные окружения для разработки
```bash
export SERVER_ADDR="localhost:50051"    # адрес gRPC сервера
export SERVER_USE_SSL="false"           # использование SSL
export LOG_LEVEL="0"                    # уровень логирования
export GOPHKEEPER_VERSION="1"           # показать версию при запуске
```

## Для пользователей

### Установка и запуск

#### Через Docker Compose (рекомендуется)
```bash
# Запуск инфраструктуры и сервера
docker-compose up -d postgres minio server

# Интерактивная сессия клиента
docker-compose up client
```

#### Самостоятельная сборка
```bash
# Убедитесь, что сервер запущен на localhost:50051
git clone <repository>
cd gophkeeper/client
go build -o gophkeeper ./cmd

# Запуск клиента
./gophkeeper
```

### Команды CLI

#### Показ версии и справки
```bash
# Показать версию
GOPHKEEPER_VERSION=1 ./gophkeeper

# Показать справку
./gophkeeper help
```

#### Регистрация и аутентификация
```bash
# Регистрация нового пользователя
./gophkeeper register

# Вход в систему
./gophkeeper login
```

#### Работа с данными

##### Сохранение данных
```bash
# Сохранить логин/пароль
./gophkeeper save login

# Сохранить банковскую карту
./gophkeeper save card

# Сохранить текстовую заметку
./gophkeeper save note

# Сохранить бинарный файл
./gophkeeper save binary
```

##### Просмотр данных
```bash
# Список всех логинов
./gophkeeper list login

# Список всех карт
./gophkeeper list card

# Получить конкретную запись по ID
./gophkeeper get login <id>
./gophkeeper get card <id>
./gophkeeper get note <id>
./gophkeeper get binary <id>
```

##### Обновление и удаление
```bash
# Обновить запись
./gophkeeper update login <id>
./gophkeeper update card <id>

# Удалить запись
./gophkeeper delete <id>
```

### Интерактивный режим

```bash
# Запуск интерактивного режима
./gophkeeper

# Пример сессии:
gophkeeper> register
Enter username: myuser
Enter password: [скрыто]
Registration successful!

gophkeeper> login
Enter username: myuser
Enter password: [скрыто]
Login successful!

gophkeeper> save login
Enter title: Gmail Account
Enter username: myuser@gmail.com
Enter password: [скрыто]
Enter URL (optional): https://gmail.com
Enter notes (optional): Personal email account
Login saved successfully! ID: abc123

gophkeeper> list login
ID: abc123 | Title: Gmail Account | Username: myuser@gmail.com

gophkeeper> get login abc123
Title: Gmail Account
Username: myuser@gmail.com
Password: [показано]
URL: https://gmail.com
Notes: Personal email account

gophkeeper> exit
Goodbye!
```

### Подключение к серверу

По умолчанию клиент подключается к `localhost:50051`. Для подключения к другому серверу:

```bash
# Через переменную окружения
SERVER_ADDR="your-server:50051" ./gophkeeper

# С использованием SSL
SERVER_ADDR="your-server:443" SERVER_USE_SSL="true" ./gophkeeper
```

## Допущения MVP и возможности развития

- только один алгоритм шифрования
- обновление через удаление + создание
- нет фетчинга данных
- нет рефреша токена (функционал готов на сервере)
