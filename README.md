# PING PONG

gRPC сервис для демонстрации базового взаимодействия по протоколу gRPC.
Сервис реализует контракт написанный в проекте [Ping pong proto](https://github.com/draugrmorar/ping_pong_proto).
Запрос принимающий Ping и отвечающий Pong на контракте gRPC.

## 🎯 Описание

Проект демонстрирует работу gRPC сервера на Go:

- Реализация контракта gRPC
- Запуск в Docker контейнере
- Запуск сервера в minikube, запуск нагрузочного скрипта и просмотр метрик в prometheus

## 🔧 Требования

- Go 1.26 или выше
- Dockerfile
- Minikube

## 🚀 Быстрый старт (Локально)

- Клонируйте репозиторий

```bash
  git clone https://github.com/draugrmorar/pingpong.git
  cd pingpong
```

- Запустите сервер командой:

```bash
make run
```

- Проверьте работу сервера командой:

```bash
make grpcurl
```

- Остановите сервер

```bash
make stop
```

## 🚀 Тестирование

- Клонируйте репозиторий

```bash
  git clone https://github.com/draugrmorar/pingpong.git
  cd pingpong
```

- Соберите docker-image

```bash
make docker-image
```

- Запустите сервер в кубере:

```bash
make kube-run
```

- Запустите тесты

```bash
make kube-tests
```

- Запустите мониторинг

```bash
make kube-monitoring
```

- Удалите поды и деплойменты

```bash
make kube-delete
```

## 📁 Структура проекта (команда tree -L 2 --dirsfirst)

```text
.
├── cmd
│   └── pingpong
├── grpcserver
│   └── pong.go
├── internal
│   └── app
├── test_grpc_request
│   └── ping_pong.http
├── Dockerfile
├── Makefile
├── README.md
├── docker-compose.yml
├── go.mod
├── go.sum
├── loadtest.yaml
├── monitoring.yaml
├── prometheus-deploy.yaml
├── rbac.yaml
└── server.yaml
```

## 🛠 Makefile команды

| Команда	             | Описание                                                  |
|----------------------|-----------------------------------------------------------|
| make tidy            | Обновить зависимости                                      |
| make run             | Запустить сервер                                          |
| make stop            | Остановить сервер                                         |
| make grpcurl         | Запустить тест запрос с grpcurl                           |
| make docker-build    | Сборка Docker образа                                      |
| make docker-up       | Запуск контейнера Docker                                  |
| make docker-down     | Остановка контейнера Docker                               |
| make docker-image    | Создание образа сервера Docker                            |
| make kube-run        | Удалить старый образ сервера и загрузить новый в minikube |
| make kube-tests      | Запустить тесты в minikube                                |
| make kube-monitoring | Запустить мониторинг в minikube                           |
| make kube-delete     | Удалить все поды в minikube                               |


