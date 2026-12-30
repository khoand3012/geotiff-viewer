# "make" builds the web pages and starts the Go server, which serves them.
# The settings are in the file .env, see .env.example.

.PHONY: start build\:client server client test

start: build\:client
	$(MAKE) --no-print-directory server

# The optimized web pages, in web/dist.
build\:client: web/node_modules
	npm --prefix web run build

# The API and the built pages, at ADDR (http://127.0.0.1:8080 without one).
server:
	go run ./cmd/server

# Development: pages that change as you edit, on http://localhost:5173. Needs
# the server too: "make -j2 server client" starts both.
client: web/node_modules
	npm --prefix web run dev

# The Go checks on Linux with GDAL: tests, go vet and gofmt. Needs only Docker.
test:
	docker compose -f compose.test.yaml run --rm --build go

# Only when the packages are missing. After a change in package.json, run
# "npm --prefix web install" yourself.
web/node_modules:
	npm --prefix web install
