# "make" builds the web pages and starts the Go server, which serves them.

.PHONY: start build\:client server client

start: build\:client
	$(MAKE) --no-print-directory server

# The optimized web pages, in web/dist.
build\:client: web/node_modules
	npm --prefix web run build

# The API and the built pages, on http://127.0.0.1:8080
server:
	go run ./cmd/server --addr=0.0.0.0:8080

# Development: pages that change as you edit, on http://localhost:5173. Needs
# the server too: "make -j2 server client" starts both.
client: web/node_modules
	npm --prefix web run dev

# Only when the packages are missing. After a change in package.json, run
# "npm --prefix web install" yourself.
web/node_modules:
	npm --prefix web install
