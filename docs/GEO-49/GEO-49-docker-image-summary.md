# The app in Docker: summary

Branch `docker-image`, 30 December 2026. [Design](GEO-49-docker-image-design.md), [plan](GEO-49-docker-image-plan.md).

## What was built

- `make`, or `docker compose up --build`, builds and starts the app on Linux with GDAL 3.13.4. Only Docker is needed. The server runs as a normal user, and only this computer can open the app with `.env.example`.
- The images are in the Docker volume `geotiff-viewer-data`. They stay when the container is removed and made again.
- `make test` runs all Go tests, `go vet` and the format check on Linux in about 40 seconds. The code that only Windows needed is gone.
- [One command](GEO-52/GEO-52-docker-image-copy-data.md) copies the old folder `data/` into the volume, one time only. The app never looks for this folder.
- The README has commands for a backup and a restore.
- README, REQUIREMENTS, the skill `build-plan` and the agents describe Docker as the only way. The pages, the API and the GDAL commands did not change.

## Checks

| Check | Result |
| --- | --- |
| `make test` | All pass. The test with the 334 MB image is skipped there and passes when it is run with the file |
| Browser | Upload, map, all five display types, all five sliders, two layers, the Reset question, download (the same file) |
| Settings | Empty `BASEMAP_URL`, unknown name, missing `.env`, an older `.env` with `DATA_DIR`: as designed |
| Copy, with test images | The Windows server and the app in Docker gave the same 155 of 155 answers |
| Copy of the real folder `data/`, with the yes of the owner | 264 files, 5,932,908,285 bytes, in 26 s. All 16 images: the download is the same as the original, and the thumbnail and a map tile work. `data/` did not change |
| Backup and restore, with test images | Missing, cut and wrong backup files delete nothing. A restore that stopped halfway can run again |
| Reviews | Each task, the whole branch, and the fixes: no critical or important finding is open |

Times on the 334 MB image. The Windows times are from GEO-11 and GEO-32, so compare them only roughly:

| Step | Windows | Docker |
| --- | --- | --- |
| Upload | 2.48 s | 2.07 s |
| First `/map` | 0.78 s | 0.22 s |
| One tile, zoom 8 / 11 / 13 | 0.29–0.36 / 0.19 / 0.17 s | 0.17 / 0.08 / 0.07 s |
| Numbers of one band, first time | 5.3 s | 3.9 s |
| Prepare a display | 1.3–3.4 s | 0.57–2.25 s |
| 12 tiles at once | 0.4–1.2 s | 0.24–0.44 s |

The reviews found two important faults, which are fixed: an `ADDR` without an address opened the app to the whole network without a message, and the first backup and restore commands could lose images.

**Not checked:**

- A computer with Linux as its own system, and a new computer without anything installed.
- The office network from a second computer, and the Windows Firewall.
- Pasting the long commands into a PowerShell window by hand. They were run from scripts.

## Decisions

| Decision | Cost if wrong |
| --- | --- |
| An `ADDR` without an address is refused, also `:8080`, which meant the whole network before. The check is in `compose.yaml` | People write `0.0.0.0:8080` |
| The Go checks see only the folders that they need, so `.env` and `data/` are not in the container | A new top folder with Go code must be added to `compose.test.yaml` |
| A restore command was added to the backup command | More text in the README |
| Two backups are kept: the new one and the one before it | An older one must be copied by hand |

## Open points

- If `.env` is missing and `ADDR` is set in the shell, Docker makes a folder with the name `.env`. No way was found to prevent it. The README says how to repair it.
- Proposed ticket: an automatic test of the address check in `compose.yaml`. It is the only protection against opening the app to the network by mistake.
- Proposed ticket: `make backup` and `make restore`, or a script. The commands in the README are long.
- `CLAUDE.md` still names the plan of GEO-1 for the build and test commands. The owner decides about the change.
- The licence of Docker Desktop has conditions for companies. The owner checks them.
- After the merge: close GEO-40 and GEO-43 as obsolete.
