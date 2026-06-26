.PHONY: up down api tidy test build health demo-friends

up:
	docker compose up -d

down:
	docker compose down

tidy:
	cd backend && GOPROXY=https://mirrors.aliyun.com/goproxy/,direct go mod tidy

api:
	cd backend && go run ./cmd/api

build:
	cd backend && go build -o bin/api ./cmd/api

test:
	cd backend && go test ./...

health:
	curl -s http://localhost:8080/health | python3 -m json.tool

poc-upload:
	curl -s -X POST http://localhost:8080/v1/poc/locations/batch \
	  -H "Content-Type: application/json" \
	  -H "X-POC-Token: dev-poc-secret" \
	  -d '{"points":[{"lat":39.9042,"lng":116.4074,"accuracy_m":10,"battery_pct":88,"network_type":"wifi","recorded_at":"2026-06-17T10:00:00Z"}]}'

poc-snapshot:
	curl -s http://localhost:8080/v1/poc/snapshot -H "X-POC-Token: dev-poc-secret"

# 演示：两个用户注册、邀请、绑定（需 API 已启动）
demo-friends:
	@echo "== User A register =="
	@A=$$(curl -s -X POST http://localhost:8080/v1/auth/register \
	  -H "Content-Type: application/json" \
	  -d '{"email":"alice@demo.local","password":"password1","nickname":"Alice"}') && \
	AT=$$(echo $$A | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])") && \
	echo "== Create invite ==" && \
	INV=$$(curl -s -X POST http://localhost:8080/v1/friends/invites \
	  -H "Authorization: Bearer $$AT") && \
	echo $$INV && \
	CODE=$$(echo $$INV | python3 -c "import sys,json; print(json.load(sys.stdin)['invite_code'])") && \
	echo "== User B register ==" && \
	B=$$(curl -s -X POST http://localhost:8080/v1/auth/register \
	  -H "Content-Type: application/json" \
	  -d '{"email":"bob@demo.local","password":"password1","nickname":"Bob"}') && \
	BT=$$(echo $$B | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])") && \
	echo "== B accepts ==" && \
	curl -s -X POST http://localhost:8080/v1/friends/invites/accept \
	  -H "Authorization: Bearer $$BT" \
	  -H "Content-Type: application/json" \
	  -d "{\"invite_code\":\"$$CODE\",\"consent\":true}" && \
	echo && echo "== A friends list ==" && \
	curl -s http://localhost:8080/v1/friends -H "Authorization: Bearer $$AT"
