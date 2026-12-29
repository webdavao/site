.PHONY: dev-server dev-web build-web build-server build seed test send-issue

dev-server:
	cd server && go run . serve --http 127.0.0.1:8090 --dev

dev-web:
	pnpm --dir web dev

build-web:
	pnpm --dir web build
	rm -rf server/pb_public
	cp -R web/dist server/pb_public

build-server:
	mkdir -p bin
	cd server && go build -o ../bin/webdavao-site .

build: build-web build-server

seed:
	cd server && go run . seed

test:
	cd server && go test -v ./...

send-issue:
	@test -n "$(SLUG)" || (echo "Usage: make send-issue SLUG=issue-1 [FLAGS='--dry-run']" && exit 1)
	cd server && go run . send-issue $(SLUG) $(FLAGS)
