# A separate package for GDAL: design

Status: **approved by the owner**, 28 December 2026. Not built yet. It starts when [Image on the world map](2026-12-28-image-on-map-design.md) is finished.

## Intent

The owner does not want the code to call GDAL commands directly. Today `internal/raster` mixes our image rules with the names, options and settings of the GDAL programs, written as plain text. After this change, only one package knows GDAL. All other code calls Go functions with types, so a wrong option is found when the code is compiled.

## Goals

- `internal/gdal` is the only package of the program that runs a GDAL program or builds its arguments.
- Helper functions with a type for each kind of value: format, data type, resampling, size, area, bands.
- No visible change: the same addresses, answers, pictures and files in `data/`.

**Not included:** a separate program or network service, a GDAL library for Go, GDAL options that we do not use, new features.

**It has failed if** a package outside `internal/gdal` still builds GDAL arguments, or a picture or a stored file changes.

## Approaches

| Approach | For and against | |
| --- | --- | --- |
| A. A Go package in the same program | Small change. Can be moved out later | **Chosen by the owner** |
| B. A separate program with a network API | Can run on another computer. Needs an API, start-up, errors and access to the same files | |
| C. One general function with a list of options | Smallest change, but the option text stays everywhere | |
| D. The library `godal` | No commands at all. Needs a C compiler and the GDAL development files, which this computer does not have | |

## Structure

Dependencies: `api → service → domain`, `raster → domain`, `raster → gdal`. `gdal` imports nothing of this project.

| File in `internal/gdal` | Content |
| --- | --- |
| `client.go` | `Client{Timeout}`. Runs a program with the environment settings. `ErrTimeout`, `ErrFailed`, `Check()` |
| `info.go` | `Info` and its types: size, bands, CRS, geotransform, control points |
| `translate.go` | `Translate` with `TranslateOptions` |
| `warp.go` | `Warp` and `WarpVRT` with `WarpOptions`. `WarpVRT` returns the VRT, so that a full disk is never a failure of GDAL |
| `transform.go` | `Transform`: converts points |
| `vrt.go` | Reads and changes VRT files, because VRT is a format of GDAL |

```go
type Format string     // WebP, GTiff, VRT, ENVI
type DataType string   // Byte, UInt16, Float64, CInt16, ...
type Resampling string // Nearest, Average
type Input struct {
	Path     string
	Upload   bool // a file from a user: do not read files next to it
	TIFFOnly bool // allow only the GeoTIFF driver
}
```

Example, the thumbnail:

```go
r.gdal.Translate(ctx, gdal.Input{Path: preview}, thumbnail, gdal.TranslateOptions{
	Format: gdal.WebP, Quality: 80, Resampling: gdal.Average, Size: &gdal.Size{Width: 256, Height: 256},
})
```

`raster` keeps our rules: the choice of bands, the brightness, the zoom levels, and the reasons why an image cannot be placed. It turns `gdal.ErrTimeout` and `gdal.ErrFailed` into the errors of `domain`.

## Rules

- **The same commands as now.** Record the exact arguments and environment settings of every GDAL command before the move. A test checks that the new functions make the same ones.
- Only the options that we use.
- A cancelled request still returns the error of its context, not `ErrFailed` or `ErrTimeout`.
- `cmd/server/main.go` calls `gdal.Check()` and does not name the GDAL programs. The message for the user stays the same.
- Tests may run GDAL directly, but only through one small helper package for tests. They check our pictures independently of the code under test.
- `REQUIREMENTS.md` section 6 describes the new package.

## Decided by the builder

These points were proposed with the design and approved with it: the file layout, `vrt.go` in the GDAL package, and direct GDAL calls in tests through one helper.
