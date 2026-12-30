# Settings in a .env file: design and plan

> **For agentic workers:** one task, done after the fixes of the image-on-map review and before the GDAL package. Test first.

**Replaced in part** by [the Docker design](../../GEO-49/GEO-49-docker-image-design.md) and the [README](../../../README.md#settings): `ADDR` has no default, `DATA_DIR` and `WEB_DIR` are fixed in the Docker image, only `.env` sets the values (except `ADDR`), the server does not run with `go run`, and `BASEMAP_VECTOR_URL` was added.

**Asked by the owner,** 28 December 2026: "make a separate .env file. move all the configuration settings to that .env and make the app read from there. Also fix point 4" (the OpenStreetMap link opens in the same tab).

**Goal:** every setting of the app is in one file, `.env`, in the project folder. The command-line options are gone. `make` and `go run ./cmd/server` use the same settings.

## Settings

| Name | Now | Default when it is missing |
| --- | --- | --- |
| `ADDR` | `-addr`, and a fixed value in the Makefile | `127.0.0.1:8080` |
| `DATA_DIR` | `-data` | `data` |
| `WEB_DIR` | `-web` | `web/dist` |
| `BASEMAP_URL` | `-basemap` | `https://tile.openstreetmap.org/{z}/{x}/{y}.png`. **Present but empty means no basemap** |
| `BASEMAP_ATTRIBUTION` | `-basemap-attribution` | `© <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">OpenStreetMap</a> contributors` |
| `MAX_FILE_MB` | constant in `main.go` and again in `web/src/api.ts` | `5000` (1 MB = 1,000,000 bytes) |
| `GDAL_TIMEOUT` | constant in `main.go` | `60s` (Go duration) |

Rules that are not settings stay in the code, for example the size of the preview, the picture quality and the zoom rules.

## Rules

- A real environment variable wins over `.env`, and `.env` wins over the default. No `.env` file is not an error.
- A wrong value stops the start with one clear line that names the setting, for example `MAX_FILE_MB must be a whole number above 0, but it is "abc".` A `.env` that cannot be read or parsed also stops the start. Never use a default in place of a wrong value.
- An unknown name in `.env` also stops the start, so that a typing mistake cannot give the default.
- `.env.example` is in git, with every setting, its default and a short comment. It has the safe address `127.0.0.1:8080`. `.env` is in `.gitignore`.
- The owner's own `.env` is made from it, with `ADDR=0.0.0.0:8080`, because `make start` does this today.
- The page gets the largest file size from `GET /api/config` as `max_file_bytes`. The upload form asks for it when the list opens. Until the answer is here, or when it fails, the form shows no limit and does not check the size: the server still refuses a large file with 413. An opened image without a position still asks for no `/api/config`.
- The development server of Vite takes the port of `ADDR` for its proxy.
- The start line and all other messages stay the same.

## Files

| Path | Change |
| --- | --- |
| `internal/config/config.go`, `config_test.go` (new) | `type Config struct{ Addr, DataDir, WebDir, BasemapURL, BasemapAttribution string; MaxFileBytes int64; GDALTimeout time.Duration }` and `func Load(envFile string) (Config, error)` |
| `cmd/server/main.go` | Uses `config.Load(".env")`. No flags and no setting constants |
| `internal/api/api.go` | `max_file_bytes` in the answer of `/api/config` |
| `web/src/api.ts`, `web/src/UploadForm.tsx`, `web/src/ListPage.tsx`, tests | The limit from the server. No `MAX_FILE_BYTES` |
| `web/vite.config.ts`, `Makefile`, `.gitignore` | Proxy port; `go run ./cmd/server` without options; `/.env` |
| `.env.example`, `.env` (new) | The settings |
| `README.md`, `REQUIREMENTS.md`, the image-on-map design | The table of settings, the privacy text (`BASEMAP_URL=`), the network text, the new link |

Read `.env` with `github.com/joho/godotenv` (MIT, no dependencies of its own). Use `godotenv.Read`, so that the process environment is not changed. **Decision of the owner,** 28 December 2026: no reader of our own (commit `3bbb66a` had one). `godotenv` removes `\` in double quotes and reads `$NAME` as a variable, so the person who writes `.env` uses paths in the Linux form (`D:/maps/images`), and single quotes for a value with `$`.

## Steps

- [x] Tests of `Load`: no file gives the defaults; a file; a real variable wins over the file; `BASEMAP_URL=` in the file gives an empty address; a variable that is set but empty; quotes in the attribution; each wrong value gives an error that names the setting; `.env.example` gives exactly the defaults.
- [x] `internal/config`, `main.go`, the Makefile, `.gitignore`, `.env.example`, `.env`.
- [x] `/api/config` and the upload form, test first.
- [x] The Vite proxy.
- [x] The link opens in a new tab: check that it does in the browser and that the image stays open.
- [x] Documents. No text about `-addr`, `-data`, `-web` or `-basemap` stays in README, REQUIREMENTS or the specs.
- [x] `go vet`, all Go tests, `npm test`, lint and build. Start the real server with a temporary `.env`-style environment, not with the owner's `data` folder.
