.PHONY: build test frontend docker-up certs

build: frontend
	docker compose up -d --build panel coredns

test:
	go test ./...

frontend:
	cd frontend && npm ci && npm run build
	rm -rf internal/web/static && cp -r frontend/dist internal/web/static

docker-up:
	docker compose up -d --build

certs:
	chmod +x scripts/init-letsencrypt.sh scripts/certbot-renew.sh scripts/certbot-deploy.sh
	./scripts/init-letsencrypt.sh
