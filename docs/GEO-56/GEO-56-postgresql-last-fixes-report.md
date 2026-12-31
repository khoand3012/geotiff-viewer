# GEO-57, GEO-58, GEO-60: findings of the last review

31 December 2026. Branch `postgresql`, base `ca0ba3c`. All findings were Minor. The approach did not change.

## Test first (fix 2)

New test `TestConnectionsAreKept`: a lock on the table holds 10 calls of `List` at the same time, then `db.Stats().Idle` must be 10. `export_test.go` gives the test the stats.

`docker compose -f compose.test.yaml run --rm --build go go test -count=1 -run TestConnectionsAreKept ./internal/store`, before the fix:

```
--- FAIL: TestConnectionsAreKept (0.03s)
    store_test.go:465: 2 connections are kept, want 10
```

## Fixes

1. `compose.yaml`: `DATA_VOLUME` is removed, both volumes have plain names. `build-plan` no longer names the variable. Old plans and reports are unchanged.
2. `store.go`: `SetMaxIdleConns(maxConns)`.
3. GEO-56 design: the status says "Built", the copy of the owner's records is open. New table of the rules that came during the work.
4. Plan: the criterion of task 4 is changed. "With the owner" has a new step 3, a backup after the copy. The old steps 3 and 4 are now 4 and 5, also in the sentence about the epic.
5. Base design: the volume name `geotiff-viewer-database`.
6. `config.go`: `DataDir` is for the images.
7. to 10. README: how to change the password in the settings table, the password of the database for a `.env` folder, the text after the restore command, the numbers of the copy.

## Checks

`docker compose -f compose.test.yaml up --build --force-recreate --no-log-prefix --attach go --exit-code-from go`: exit code 0, after all fixes.

```
== gofmt
== vet
== test
ok  	geotiff-viewer/internal/api	14.360s
ok  	geotiff-viewer/internal/config	0.039s
ok  	geotiff-viewer/internal/domain	0.018s
ok  	geotiff-viewer/internal/gdal	4.428s
ok  	geotiff-viewer/internal/gdal/gdaltest	0.095s
ok  	geotiff-viewer/internal/raster	44.526s
ok  	geotiff-viewer/internal/service	0.849s
ok  	geotiff-viewer/internal/store	14.228s
All checks passed.
```

Then `docker compose -f compose.test.yaml down`, without `--volumes`.

`docker compose config` only, in two copies (`git archive` plus the changed files), with the `.env` of "A test server":

| Copy | Project | Volumes |
| --- | --- | --- |
| Name replaced by `last56test` | `last56test` | `last56test-data`, `last56test-database` |
| Name not replaced | `geotiff-viewer` | `geotiff-viewer-data`, `geotiff-viewer-database` |

Nothing was started from the copies, and they are removed. No container, volume or image with `last56` exists.

## Not checked

- No test server was started: the change of `compose.yaml` was checked with `config` only.
- The web checks: `web/` did not change.
- The README commands were not run again: only the text around them changed.
