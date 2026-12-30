# "make" builds the Docker image and starts the app. Ctrl+C stops it.
# The settings are in the file .env, see .env.example.

.PHONY: start client test

start:
	docker compose up --build

# Development: pages that change as you edit, on http://localhost:5173. Needs
# the app too: "make -j2 start client" starts both.
client: web/node_modules
	npm --prefix web run dev

# The Go checks on Linux with GDAL: tests, go vet and gofmt. Needs only Docker.
test:
	docker compose -f compose.test.yaml run --rm --build go

# Only when the packages are missing. After a change in package.json, run
# "npm --prefix web install" yourself.
web/node_modules:
	npm --prefix web install
