# Economy Simulator — Makefile
# ─────────────────────────────────────────────────────────────────────────────
.PHONY: up down build logs ps tidy health

## Start all services (build if needed)
up:
	docker-compose up --build -d

## Stop and remove containers
down:
	docker-compose down

## Build all images
build:
	docker-compose build

## Tail logs from all services
logs:
	docker-compose logs -f

## Show running containers
ps:
	docker-compose ps

## Health-check all services
health:
	@echo "API Gateway      :" && curl -s http://localhost:8080/health | python -m json.tool
	@echo "Auth Service     :" && curl -s http://localhost:8081/health | python -m json.tool
	@echo "Company Service  :" && curl -s http://localhost:8082/health | python -m json.tool
	@echo "Inventory Service:" && curl -s http://localhost:8083/health | python -m json.tool
	@echo "Product Service  :" && curl -s http://localhost:8084/health | python -m json.tool
	@echo "Factory Service  :" && curl -s http://localhost:8085/health | python -m json.tool
	@echo "Market Service   :" && curl -s http://localhost:8086/health | python -m json.tool
	@echo "Matching Engine  :" && curl -s http://localhost:8087/health | python -m json.tool
	@echo "Transaction Svc  :" && curl -s http://localhost:8088/health | python -m json.tool
	@echo "Simulation Svc   :" && curl -s http://localhost:8089/health | python -m json.tool
	@echo "Bot Service      :" && curl -s http://localhost:8090/health | python -m json.tool
	@echo "Economy Service  :" && curl -s http://localhost:8091/health | python -m json.tool
	@echo "Analytics Service:" && curl -s http://localhost:8092/health | python -m json.tool

## Run go mod tidy in all services and shared
tidy:
	cd shared && go mod tidy
	cd services/api-gateway && go mod tidy
	cd services/auth-service && go mod tidy
	cd services/company-service && go mod tidy
	cd services/inventory-service && go mod tidy
	cd services/product-service && go mod tidy
	cd services/factory-service && go mod tidy
	cd services/market-service && go mod tidy
	cd services/matching-engine && go mod tidy
	cd services/transaction-service && go mod tidy
	cd services/simulation-service && go mod tidy
	cd services/bot-service && go mod tidy
	cd services/economy-service && go mod tidy
	cd services/analytics-service && go mod tidy
