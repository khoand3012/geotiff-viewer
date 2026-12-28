# GDAL package, Task 1: record the commands of today

GDAL used: GDAL 3.13.4 "Iowa City", released 2026/12/07. Go: CGO_ENABLED=0.

## Step 1: the test

`internal/raster/commands_test.go` holds `TestCommands`. All cases write one text, compared with `internal/raster/testdata/commands.golden`. `-update` writes the file. CRLF line ends are accepted when reading.

Choices:

- All folders of the cases are under one temporary folder, which becomes `<tmp>`. So a path reads, for example, `<tmp>/picture-bands/image/render-*/small.tif`, and a temporary folder made in another place would change the file.
- Each case copies its file to `image/original.tif`, as the server does. So no testdata path is in the recording.
- Three cases are not in the table of the plan. They were needed for every option: "wide control points" (`gdaltransform -tps`), "small" (thumbnail without `-outsize`), "band without values" (`-scale_1` and `-scale_3` without `-scale_2`).
- The cases "control points", "wide", "wide control points" and "no CRS" call `Inspect` and `Render` without a recording, as set-up.

## Step 2: without the hook

`go test ./internal/raster -run TestCommands`

```
internal\raster\commands_test.go:37:34: undefined: command
internal\raster\commands_test.go:92:46: unknown field trace in struct literal of type Renderer
FAIL	geotiff-viewer/internal/raster [build failed]
```

## Step 3: the hook and the golden file

The only production change is in `render.go`: the field `trace`, the type `command`, and the call in `runInput`. To record the standard input, the hook reads it and gives the tool a copy. This happens only when `trace` is set.

The first recording was wrong: the first `gdalwarp` of the control point cases had no files. `position` appends to the same slice later, so the recorder now copies the arguments. The program was not affected, because `exec` takes its own copy.

Tools in the file: `gdalinfo` (16 commands), `gdal_translate` (43), `gdalwarp` (13), `gdaltransform` (2).

### Every option that the code can build

| Tool | Option | A case that records it |
| --- | --- | --- |
| gdalinfo | `-json -if GTiff` (upload) | picture bands: Inspect |
| gdalinfo | `-json` without `-if` (grid.vrt) | picture bands: PrepareMap |
| gdal_translate | `-q`, `-of GTiff`, `-ot Float64`, `-if GTiff`, `-b N`, `-b mask,N` | picture bands: Render |
| gdal_translate | `-outsize` (small.tif), and without it | picture bands: Render; 8-bit colour: Render |
| gdal_translate | `--config GDAL_TIFF_INTERNAL_MASK YES`, `-expand rgb`, `-mask mask,N`, `-a_nodata none` | colour table: Render |
| gdal_translate | `-of ENVI -co INTERLEAVE=BSQ` | picture bands: Render |
| gdal_translate | `-of WEBP -co QUALITY=80 -ot Byte -colorinterp` | picture bands: Render |
| gdal_translate | `-scale_1`, `-scale_2`, `-scale_3`; none; 1 and 3 only | picture bands; 8-bit colour; band without values |
| gdal_translate | `-b 1 -b 2 -b 3 -b mask,N` (expanded colours) | colour table: Render, PrepareMap, Region |
| gdal_translate | `-r average`, with and without `-outsize` | picture bands: Render; small: Render |
| gdal_translate | level VRT from bands: `-if GTiff -of VRT`, with and without `-outsize` | picture bands: PrepareMap (level-0, level-1) |
| gdal_translate | colour table VRT `expanded-K.vrt`, with and without `-outsize` | colour table: PrepareMap |
| gdal_translate | level VRT from colours: no `-if`, no `-scale` | colour table: PrepareMap |
| gdal_translate | `base.vrt`: `-q -of VRT` | picture bands: PrepareMap |
| gdal_translate | `position.vrt`: `-if GTiff -of VRT -outsize` | picture bands: PrepareMap |
| gdal_translate | `-srcwin`, with and without `-outsize` (bands) | picture bands: Region, both |
| gdal_translate | `-srcwin`, with and without `-outsize` (colour table, two commands) | colour table: Region, both |
| gdalwarp | `-q -of VRT -t_srs EPSG:3857` to `/vsistdout/` | picture bands: PrepareMap |
| gdalwarp | `-to ONLY_BEST=YES -to ALLOW_BALLPARK=NO` | picture bands: PrepareMap |
| gdalwarp | `-tps` with VRT, both commands | control points: PrepareMap |
| gdalwarp | `-of WEBP -co QUALITY=80 -te -ts -dstalpha -r near` | picture bands: Tile, from a level |
| gdalwarp | `-r average` (base.vrt) | picture bands: Tile, from the base |
| gdalwarp | `-tps` on a tile | control points: Tile |
| gdaltransform | `-t_srs EPSG:3857 -output_xy`, standard input | wide: PrepareMap |
| gdaltransform | `-tps` | wide control points: PrepareMap |

Environment: `GDAL_PAM_ENABLED=NO` on every command. `GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR` on the commands that have it today.

## Step 4: stable, and it sees a change

5 runs without `-update`: all `ok` (about 16 s each). A run with the golden file changed to CRLF: `ok`.

Thumbnail option `average` changed to `bilinear` in `render.go`, then changed back:

```
--- FAIL: TestCommands
    the commands changed at line 48 of testdata\commands.golden (== picture bands: Render)
        got:  "  -r bilinear"
        want: "  -r average"
```

## Step 5: the program of today

`C:/Users/Admin/AppData/Local/Temp/claude/s/743518228995/scratchpad/gdal/before.exe`, built from commit 76f841e, before any change of this task. Not started.

## Step 6: all checks

`go test ./internal/raster`: ok (68 s). All other packages: ok. `go vet ./...`: exit 0. `gofmt -l cmd internal`: empty.

## Not checked

- Another computer or another GDAL version. The `-scale` values and the `-te` numbers come from GDAL results and from float arithmetic, so they can differ there. Then the file must be written again with the old code.
- Failure paths record no other command: a CRS that cannot be converted and an approximate position stop after, or repeat, commands that are recorded.
