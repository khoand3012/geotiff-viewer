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
# "up" and not "run", so that the test database stops at the end.
# --force-recreate: "up" must not show the result of a container of another run.
test:
	docker compose -f compose.test.yaml up --build --force-recreate --no-log-prefix --attach go --exit-code-from go

# Only when the packages are missing. After a change in package.json, run
# "npm --prefix web install" yourself.
web/node_modules:
	npm --prefix web install
