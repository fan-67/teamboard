.PHONY: dev-backend dev-frontend build test backup clean

build:
	npm --prefix frontend run build
	cd backend && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/teamboard ./cmd/server

dev-backend:
	cd backend && go run ./cmd/server serve

dev-frontend:
	npm --prefix frontend run dev

test:
	cd backend && go test -v ./...

backup:
	./backend/bin/teamboard backup

clean:
	rm -rf backend/bin backend/internal/web/dist/*
