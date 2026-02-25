# Makefile Ping pong сервера
PORT = 50051

.PHONY: tidy
tidy:
	@echo "🔄Обновление зависимостей"
	go mod tidy

.PHONY: run
run:
	@echo "🚀Запускаем grpc сервер"
	go run cmd/pingpong/main.go -port $(PORT)

.PHONY: stop
stop:
	@PID=$$(lsof -ti:$(PORT) 2>/dev/null || echo ""); \
	if [ -n "$$PID" ]; then \
	    echo "⛔️Остановка процесса на порту $(PORT)..."; \
	    kill -TERM $$PID 2>/dev/null || true; \
	fi

.PHONY: grpcurl
grpcurl:
	@echo "🩺Проверка работы сервера командой grpcurl"
	grpcurl -plaintext -d '{"ping": "ping"}' 0.0.0.0:$(PORT) pingpong.Ping/Ping

.PHONY: docker-build
docker-build:
	@echo "🐳 Сборка Docker образов..."
	docker-compose build

.PHONY: docker-up
docker-up:
	@echo "🐳 Запуск контейнеров..."
	docker-compose up -d
	@echo "✅ Сервер доступен на localhost:50051"

.PHONY: docker-down
docker-down:
	@echo "🐳 Остановка контейнеров..."
	docker-compose down

.PHONY: docker-image
docker-image:
	@echo "🐳 Создание образа сервера..."
	docker rmi pingpong:latest
	docker build --no-cache -t pingpong:latest .

.PHONY: kube-run
kube-run:
	@echo "🕸️ Удалить старый образ сервера и загрузить новый..."
	kubectl delete deployment grpc-server
	minikube image rm pingpong:latest
	minikube image load pingpong:latest
	kubectl apply -f server.yaml

.PHONY: kube-tests
kube-tests:
	@echo "🕸️ Запустить тесты..."
	kubectl delete job grpc-load-test
	kubectl apply -f loadtest.yaml
	sleep 5
	kubectl logs -f job/grpc-load-test
	sleep 35

.PHONY: kube-monitoring
kube-monitoring:
	@echo "🕸️ Запустить мониторинг..."
	minikube service prometheus -n monitoring

.PHONY: kube-delete
kube-delete:
	@echo "🕸️ Удалить все поды в миникубере..."
	kubectl delete deployment grpc-server
	kubectl delete deployment prometheus-operator
	kubectl delete pods --all --all-namespaces

