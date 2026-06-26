.PHONY: backend-run backend-build web-dev docker-up docker-down proto

# ── Backend ───────────────────────────────────────────────────────────────────
backend-run:
	cd backend && go run cmd/main.go

backend-build:
	cd backend && go build -o bin/api cmd/main.go

# ── Web ───────────────────────────────────────────────────────────────────────
web-dev:
	cd web && npm run dev

web-build:
	cd web && npm run build

# ── Android ───────────────────────────────────────────────────────────────────
android-build:
	cd android-app && ./gradlew assembleDebug

android-proto:
	cd android-app && generate_protos.bat

# ── Docker (full stack) ───────────────────────────────────────────────────────
docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down
