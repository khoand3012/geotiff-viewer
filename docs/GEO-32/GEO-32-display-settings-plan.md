# Display Settings Implementation Plan

> **For agentic workers:** built with the project skill [build-plan](../../.claude/skills/build-plan/SKILL.md), task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** the user can choose for each layer how its values become colours: bands and range, a colour ramp or classes, colours for codes, or hillshade.

**Architecture:** the settings are a value of the package `domain`, with one text form that is used in the tile address. `raster` makes one folder of small VRT files for each group of settings, and makes tiles from it as from `map/` now. The page asks `/display` first and then gives the layer the new tile address.

**Tech Stack:** Go 1.27, GDAL 3.13 command-line tools (new: `gdaldem`), React 19, OpenLayers 10.11, Tailwind, Vitest. No new package.

**Spec:** [Display settings of a layer](GEO-32-display-settings-design.md)

Status: **approved by the owner**, 29 December 2026.

## Tickets

All are under the epic GEO-32.

| Task | Ticket | Type | Title | Depends on |
| --- | --- | --- | --- | --- |
| 1 | GEO-33 | Task | Give the numbers of a band | – |
| 2 | GEO-34 | Task | Make tiles with chosen bands and range | 1 |
| 3 | GEO-35 | Story | Choose the bands and the range of a layer | 2 |
| 4 | GEO-36 | Story | Show one band with a colour ramp or classes | 3 |
| 5 | GEO-37 | Story | Give each code its own colour | 4 |
| 6 | GEO-38 | Story | Show elevation as hillshade | 3 |
| 7 | GEO-39 | Task | Check the display settings and update the documents | 1–6 |

The description and the acceptance criteria of each ticket are at the start of its task.

## Global Constraints

- Work on the branch `display-settings`, made from `main`. Its first commit has the design and this plan.
- No new Go module or npm package. No WebGL. No Python.
- **Automatic does not change:** the present entries of `internal/raster/testdata/commands.golden` stay byte for byte. New entries may be added. Tiles without settings keep their address, commands and answers.
- Only `internal/gdal` knows GDAL commands (`TestOnlyHere`). `domain` imports nothing from the project.
- No text from a request goes into a command, a file name or a VRT. Numbers are parsed and written again. Names are found in a fixed list. The folder name is a hash.
- Numbers must be finite. `NaN` and `Inf` are refused, because Go parses them.
- Every VRT names its source relative to itself. A folder is made under a temporary name and then renamed.
- Commands that open the upload, directly or through a VRT, keep `EMPTY_DIR`, and `-if GTiff` where the tool has it.
- Texts of messages and errors are exactly those of the design.
- Present tests keep their assertions.
- Checks: those of the changed part, as in the skill.

## Review Focus

1. A file with an internal mask or an alpha band, not NoData: masked places stay transparent in every type (tasks 2, 4, 5, 6).
2. A range of exactly 0–255: GDAL then leaves the scale out of the VRT, and the lookup table must still be set (task 2).
3. A code file with averaged overviews: no new codes, in the list, the level files and `picture.tif` (task 5).
4. Two requests for the same new display at the same time, and a display that is deleted while its tiles are read (task 2).
5. The user changes a setting twice quickly: the answer of the first request must not win (task 3).
6. The borders between two hillshade tiles, also between `level-K.vrt` and `base.vrt` zooms (task 6).

## File Structure

| Path | Change |
| --- | --- |
| `internal/domain/display.go` (new) | `Display`, its checks and its text form |
| `internal/domain/ramps.go` (new) | The six ramps |
| `internal/domain/lookup.go` (new) | Lookup entries, class limits, legend |
| `internal/gdal/statistics.go`, `hillshade.go` (new) | `gdalinfo -stats`, `gdaldem hillshade` |
| `internal/gdal/vrt.go`, `translate.go`, `warp.go`, `client.go` | `SetVRTLookup`, `NoOverviews`, `Lossless`, `NoData`, the check for `gdaldem` |
| `internal/raster/bands.go`, `display.go` (new) | Numbers of a band, files and tiles of a display |
| `internal/raster/place.go` | The loop over the levels becomes a function that both use |
| `internal/service/displays.go` (new) | Use cases, and the limit of 10 |
| `internal/api/display.go` (new), `tiles.go` | The two addresses, and settings for tiles |
| `web/src/shared/api.ts` | `getBand`, `getDisplay` |
| `web/src/image/sidebar/DisplayPanel.tsx`, `display.ts`, `Legend.tsx` (new) | The panel, its state, the legend |
| `web/src/image/sidebar/layers.ts`, `LayersTab.tsx`, `LayerMenu.tsx` | The display of each layer, the icon button, the entry of the menu |
| `web/src/image/map/mapSetup.ts` | A new tile address for a present layer |

---

### Task 1 (GEO-33): Give the numbers of a band

> **Ticket (Task).** The panel needs the range, the percentiles and the codes of a band.
> **Acceptance criteria**
> - `GET /api/images/{id}/bands/{band}` answers with `min`, `max`, `mean`, `stddev`, `low`, `high` and `codes`, as in the design.
> - `min`, `max`, `mean` and `stddev` use all pixels. NoData, masked pixels, NaN and infinite values are left out.
> - `codes` is null for a band with other than whole numbers, or with more than 256 different values.
> - A second request runs no GDAL command.
> - An unknown image or band gives 404. A band without any valid value gives 422 `This band has no values.`

**Files:** create `internal/gdal/statistics.go`, `internal/raster/bands.go`, `internal/service/displays.go`, `internal/api/display.go`, and their tests. Modify `internal/gdal/translate.go`, `internal/service/service.go`, `internal/api/api.go`.

**Interfaces, produces:**

```go
// domain
type BandNumbers struct {
	Min, Max, Mean, StdDev float64 // of all pixels
	Low, High              float64 // 2nd and 98th percentile, of the small version
	Codes                  []int   // sorted; nil when the band has no codes
}
var ErrNoValues = errors.New("the band has no values")
func Codes(values, mask []float64, most int) []int

// gdal
type Statistics struct{ Min, Max, Mean, StdDev float64 }
func (c Client) Statistics(ctx context.Context, in Input, band, alpha int) (s Statistics, ok bool, err error)
// new in TranslateOptions:
NoOverviews bool // -oo OVERVIEW_LEVEL=NONE

// raster; keeps the answer in dir/bands/{band}.json
func (r Renderer) BandNumbers(ctx context.Context, src, dir string, band int) (domain.BandNumbers, error)

// service
func (s *Service) BandNumbers(ctx context.Context, img domain.Image, band int) (domain.BandNumbers, error)
```

- [x] **Step 1: Failing tests of `domain.Codes`:** sorted without repeats; skips mask 0, NaN and infinite; nil for `1.5`; 256 values give a list, 257 give nil; negative codes work.
- [x] **Step 2: Run** `go test ./internal/domain`. Expected: FAIL, `Codes` is undefined. **Implement, run again:** PASS.
- [x] **Step 3: Failing test of `gdal.Statistics`** on a small Float32 file with known values and NoData: exact min, max and mean. `ok` is false for a file with only NoData. There `gdalinfo` succeeds with exit code 0 and leaves the numbers out, so decide from the output, not from the code.
- [x] **Step 4: Implement.** First make a VRT of one band with its mask: `gdal_translate -of VRT -b N -mask mask,N`, without `-a_nodata none`, because that counts the NoData pixels. When the file has an alpha band, the asked band is another one and the mask flags of the asked band do not contain `PER_DATASET`, the mask is the alpha band (`-mask A`). Then `gdalinfo -json -stats` on it, so that the other bands are not read. Read the metadata `STATISTICS_MINIMUM`, `_MAXIMUM`, `_MEAN` and `_STDDEV`, because the JSON fields are rounded to 3 decimals. GDAL counts infinite values, and for most data types it uses only one of the mask and NoData. So the band of the VRT gets the pixel function `reclassify` (the declared NoData value, `-inf` and `inf` to `nan`, the rest `PASS_THROUGH`), as Float64 and without a NoData value of its own: at once when the band has a declared NoData value or the alpha band is its mask, else only when a number is not finite or GDAL finds no value, with a second `gdalinfo`.
- [x] **Step 5: Failing tests of `raster.BandNumbers`:** a 16-bit file, a file with an internal mask, a file with NaN; `codes` of a file with averaged overviews has only the real codes (make it with `gdaladdo -r average` through `gdaltest`); the second call runs no command (count with `trace`); a failure leaves no file in `bands/`.
- [x] **Step 6: Implement.** Read the small version as `stretch` does, for one band and its mask (the same mask as in step 4; there only an alpha above 0 counts, and the declared NoData value is skipped too). Move the shared part of `stretch` into a function. Every type gets `NoOverviews`, because averaged copies hold values that are in no pixel. Write the JSON file under a temporary name and rename it.
- [x] **Step 7: Failing tests of the service and the API:** 200 with the exact JSON; 404 for band 0, 99 and `x`; 404 for a hidden image; 422 without values; the band numbers have their own lock for each image, so that the map does not wait, and use one of the tile places.
- [x] **Step 8: Implement. Run all Go checks.** Expected: PASS, and `commands.golden` has only additions.
- [x] **Step 9: Commit:** `feat: give the numbers of a band`

### Task 2 (GEO-34): Make tiles with chosen bands and range

> **Ticket (Task).** The server can draw an image with other bands and another range than the automatic ones.
> **Acceptance criteria**
> - `GET /api/images/{id}/display?type=rgb&band=4&band=3&band=2&min=…&max=…` and `type=grey` answer with a tile address and a legend.
> - The tiles of that address have the chosen bands and range at all zooms, and masked places are transparent.
> - Wrong settings give 400 `These display settings are not valid.`, for `/display` and for tiles.
> - An image has at most 10 displays on the disk. A tile of a deleted display is made again.
> - Tiles without settings run the same commands as before.

**Files:** create `internal/domain/display.go`, `internal/domain/lookup.go`, `internal/raster/display.go`, and tests. Modify `internal/gdal/vrt.go`, `internal/raster/place.go`, `internal/service/displays.go`, `internal/service/maps.go`, `internal/api/display.go`, `internal/api/tiles.go`.

**Interfaces, produces:**

```go
// domain
type DisplayType string
const (
	DisplayRGB  DisplayType = "rgb"
	DisplayGrey DisplayType = "grey"
)
type Display struct {
	Type   DisplayType
	Bands  []int        // from 1: three for rgb, else one
	Ranges [][2]float64 // for each band; low may equal high
}
var ErrDisplay = errors.New("the display settings are not valid")
func (d Display) Check(bands []Band) error // ErrDisplay
func (d Display) Query() string            // the only text form, always in the same order
func (d Display) Key() string              // 32 hex digits of the SHA-256 of Query

type LookupEntry struct{ Value float64; Out uint8 }
func (d Display) Lookup() [3][]LookupEntry // for red, green and blue

type LegendEntry struct{ Value float64; Color string } // "#rrggbb"
type Legend struct{ Kind string; Entries []LegendEntry }
func (d Display) Legend() *Legend // nil for rgb

// gdal: replaces the scale of each picture band. An error when a band has none.
func SetVRTLookup(file string, bands [3][]LookupPoint) error
type LookupPoint struct{ In float64; Out uint8 }

// raster: dir/displays/{key}
func (r Renderer) PrepareDisplay(ctx context.Context, src, dir string, p domain.Placement, d domain.Display) error
func (r Renderer) DisplayTile(ctx context.Context, dir string, p domain.Placement, d domain.Display, z, x, y int, dst string) error

// service
func (s *Service) Display(ctx context.Context, img domain.Image, d domain.Display) error
func (s *Service) DisplayTile(ctx context.Context, img domain.Image, d domain.Display, z, x, y int) ([]byte, error)
```

- [x] **Step 1: Failing tests of `domain`:**
  - `Check` refuses: an unknown type, 2 bands for `rgb`, band 0, a band that the image does not have, a missing range, low above high, NaN, infinite.
  - `Query` of the same settings is the same text. `Lookup` of the range 80–716 is `80→0, 716→255`. For low equal to high it is one entry with 128.
  - `Legend` of `grey` has the two ends, `#000000` and `#ffffff`.
- [x] **Step 2: Run, implement, run.** `go test ./internal/domain`
- [x] **Step 3: Failing tests of `gdal.SetVRTLookup`** with GDAL: known values give the known output; a value below and above the range keeps the end; **the range 0–255 works**; a VRT made without a scale gives an error; the alpha band is unchanged.
- [x] **Step 4: Implement.** Replace `<ScaleOffset>` and `<ScaleRatio>` in the first three bands with `<LUT>in:out,…</LUT>`. Write numbers with `strconv.FormatFloat(v, 'g', -1, 64)`. The VRT must have been made with `-scale_N 0 1 0 255`.
- [x] **Step 5: Move the loop over the levels** of `writeVRTs` into a function that gets the options of a level and what to do with the file. Run `go test ./internal/raster`. Expected: PASS with an unchanged `commands.golden`.
- [x] **Step 6: Failing tests of `PrepareDisplay` and `DisplayTile`** on `multispectral_4band.tif`-like files: the colour of a known place at level 0, at a level above 0 and from `base.vrt`; an internal mask, an alpha band and NoData are transparent; an image with control points; an image without a CRS; a file that has a colour table, shown with `grey`; a failure leaves no folder.
- [x] **Step 7: Implement.** `picture.tif` is made from a level VRT of at most 2048 pixels, as GeoTIFF with 4 Byte bands and DEFLATE. `base.vrt` gets the position with the code of `writeBase`. `tileSource` stays the only place that chooses the file.
- [x] **Step 8: Failing tests of the service:** two calls at the same time prepare once; the eleventh display removes the one that was used longest ago; a tile without its folder prepares it again; a folder that cannot be renamed stays and is no error; a hidden or not placed image.
- [x] **Step 9: Implement.** "Used" is the modification time of the folder. `Display` and a tile set it, at most once a minute. Delete under an own lock for the displays of the image, not the lock of the image, so that the map does not wait: rename to `old-*`, then remove.
- [x] **Step 10: Failing tests of the API:** the exact JSON; tiles with settings have `immutable`; each wrong parameter gives 400, also an unknown one and one that is given twice; `…/tiles/{z}/{x}/{y}?v=1` is as before.
- [x] **Step 11: Implement. Run all Go checks.**
- [x] **Step 12: Commit:** `feat: make tiles with chosen bands and range`

### Task 3 (GEO-35): Choose the bands and the range of a layer

> **Ticket (Story).** As a user, I want to choose the bands and the range of a layer, so that I can see details that the automatic display hides.
> **Acceptance criteria**
> - Each layer row has an icon button with a palette and the tooltip "Display". It works with the mouse and the keyboard, and is disabled for a layer that is not on the map. The menu has the entry "Display" too.
> - The panel takes the place of the list. "←" and Escape go back, and the viewer stays open.
> - I can choose Automatic, Colour or Grey, the bands, and 2–98%, min–max, mean ± 2 SD or fixed.
> - The map changes when I release or leave a control. It keeps the old display until then, and after a failure.
> - Two layers can have different displays. "Reset" gives the automatic display.
> - Min not lower than max shows `The minimum must be lower than the maximum.` and sends nothing.

**Files:** create `web/src/image/sidebar/DisplayPanel.tsx`, `display.ts`, and tests. Modify `api.ts`, `layers.ts`, `LayersTab.tsx`, `LayerMenu.tsx`, `mapSetup.ts`, `ImageView.tsx`, and tests.

**Interfaces, produces:**

```ts
// shared/api.ts
export interface BandNumbers {
  min: number; max: number; mean: number; stddev: number
  low: number; high: number; codes: number[] | null
}
export interface Legend { kind: 'ramp' | 'classes' | 'codes'; entries: { value: number | null; color: string }[] }
export interface DisplayAnswer { tiles: string; legend: Legend | null }
export function getBand(id: string, band: number, signal: AbortSignal): Promise<BandNumbers>
export function getDisplay(id: string, query: string, signal: AbortSignal): Promise<DisplayAnswer>

// sidebar/display.ts: no React
export type RangeMode = 'percent' | 'minmax' | 'stddev' | 'fixed'
export type Settings =
  | { type: 'automatic' }
  | { type: 'rgb'; bands: [number, number, number]; range: RangeMode; ranges: [number, number][] }
  | { type: 'grey'; band: number; range: RangeMode; ranges: [number, number][] }
export function rangeOf(mode: Exclude<RangeMode, 'fixed'>, numbers: BandNumbers): [number, number]
export function queryOf(settings: Settings): string // '' for automatic

// sidebar/layers.ts: new in Layer and Layers
settings: Settings
display: DisplayAnswer | null // null: automatic
requestDisplay(id: string, draft: Draft): void // the request belongs to the layer, not to the panel
```

- [x] **Step 1: Failing tests of `display.ts`:** the four ranges (mean 100, SD 20 gives 60 and 140), and the query of each type.
- [x] **Step 2: Run, implement, run.**
- [x] **Step 3: Failing tests of `layers.ts` and `mapSetup.ts`:** a new layer is automatic; `setDisplay` changes one layer; a layer that is added again is automatic; `setLayers` with a new address calls `setUrl` of the same source once, and with the same address not at all. OpenLayers keeps the old tiles on the screen while the new ones load.
- [x] **Step 4: Implement.** `ImageView` gives the map `display?.tiles ?? placement.tiles`.
- [x] **Step 5: Failing tests of the row and the menu:** the button `Display of river.tif` with the tooltip `Display`; disabled when not placed; the menu entry; both open the panel; a removed layer closes it; the focus goes back to the button.
- [x] **Step 6: Implement with `IconButton` and `Palette`** (size 16, class `rowButton`), left of "×".
- [x] **Step 7: Failing tests of the panel:** the numbers appear after `getBand`; a new number makes the range "Fixed"; the request goes out on blur and Enter, not while typing; `Loading…`; the text after a failure; **a slow first answer does not replace a newer one**; the message for min and max; Escape does not reach the viewer; "Reset".
- [x] **Step 8: Implement.** One `AbortController` for the running request. Native `select` and `input` elements with labels.
- [x] **Step 9: Run all web checks. Commit:** `feat: choose the bands and the range of a layer`

### Task 4 (GEO-36): Show one band with a colour ramp or classes

> **Ticket (Story).** As a user, I want to show one band with a colour ramp or in classes, so that I can read values such as elevation from the colours.
> **Acceptance criteria**
> - I can choose grey, viridis, magma, cividis, RdBu or BrBG, and reverse it.
> - I can choose smooth, or 3 to 9 classes with equal intervals or quantiles.
> - A diverging ramp has a middle value, 0 at the start, with the same distance on both sides.
> - The legend is below the row and agrees with the map. Classes show their limits.
> - A class tile has only the colours of its classes. A value on a limit is in the lower class.

**Files:** create `internal/domain/ramps.go`, `web/src/image/sidebar/Legend.tsx`. Modify the display files of tasks 2 and 3, `internal/gdal/translate.go` and `warp.go` (`Lossless`).

**Interfaces, produces:** `DisplayRamp`, and in `Display`: `Ramp string`, `Reverse bool`, `Limits []float64`. `func EqualLimits(low, high float64, n int) []float64`, `func QuantileLimits(sorted []float64, n int) []float64`. In the API: `ramp`, `reverse`, `limits`, or `classes` with `mode`. In `Settings`: the type `ramp`.

The stops, from low to high. The first three have 17 stops from Matplotlib, the last two 9 from ColorBrewer:

```
grey    #000000 #ffffff
viridis #440154 #48186a #472d7b #424086 #3b528b #33638d #2c728e #26828e #21918c #1f9f88 #27ad81 #3dbc74 #5cc863 #81d34d #aadc32 #d5e21a #fde725
magma   #000004 #0a0822 #1d1147 #36106b #51127c #6a1c81 #832681 #9c2e7f #b73779 #cf4070 #e55064 #f4695c #fb8761 #fea571 #fec287 #fde0a1 #fcfdbf
cividis #00224e #002e6a #1a386f #32436d #434e6c #535a6d #61656f #6f7073 #7d7c78 #8b8778 #9a9376 #aaa073 #bbad6d #ccba64 #ddc858 #efd748 #fee838
RdBu    #b2182b #d6604d #f4a582 #fddbc7 #f7f7f7 #d1e5f0 #92c5de #4393c3 #2166ac
BrBG    #8c510a #bf812d #dfc27d #f6e8c3 #f5f5f5 #c7eae5 #80cdc1 #35978f #01665e
```

- [x] **Step 1: Failing tests of `domain`:** equal limits of 0–100 in 4 classes are 25, 50, 75; quantile limits of 1 to 100 in 4 classes put 25 values in each; equal neighbours among quantile limits are joined, so there can be fewer classes; reverse; the colours of `n` classes are the ramp at `i / (n − 1)`; class entries are the limit and `math.Nextafter(limit, +Inf)`.
- [x] **Step 2: Run, implement, run.**
- [x] **Step 3: Failing tests with GDAL:** 299.5, 300, 300.0001, 500 and 501 with the limits 300 and 500 are in the classes 1, 1, 2, 2, 3; a class tile in WebP has only class colours, also from `base.vrt`; a smooth tile has the colour of the ramp ± 3 because of the WebP quality; an internal mask is transparent.
- [x] **Step 4: Implement.** `Lossless` is `-co LOSSLESS=YES` in place of `QUALITY`. Classes use `near` for all tiles.
- [x] **Step 5: Failing tests of the API:** `classes=5&mode=quantile` gives an address with `limits` and without `classes`; that address has the same legend; limits that do not rise, more than 8 limits and an unknown ramp give 400.
- [x] **Step 6: Implement. Run all Go checks.**
- [x] **Step 7: Failing web tests:** ramp and class controls; the middle value only for RdBu and BrBG, and −40 to 90 around 0 becomes −90 to 90 (the page calculates it and sends min and max); the legend for ramp and classes, with text for screen readers; no legend for Automatic and Colour; `This band has only one value.`
- [x] **Step 8: Implement.** The choice of the ramp shows a strip with its colours. Run all checks.
- [ ] **Step 9: Commit:** `feat: show one band with a colour ramp or classes`

### Task 5 (GEO-37): Give each code its own colour

> **Ticket (Story).** As a user, I want to give each code of a land cover image its own colour, so that I can tell the classes apart.
> **Acceptance criteria**
> - "Codes" can be chosen only for a band with whole numbers and at most 256 different values. If not, it says `More than 256 different values`.
> - Each code has a different start colour, and I can change each one.
> - The map has only the colours of the codes, also when the file has averaged overviews.
> - A code that is not in the list is grey, and the legend has "Other".

**Interfaces, produces:** `DisplayCodes`, `Display.Colors []CodeColor`, `type CodeColor struct{ Code int; Color [3]uint8 }`. In the API: `color=1:440154`, once for each code.

- [x] **Step 1: Failing tests of `domain`:** entries for 1, 2 and 6: 1, 2, 4 and 6 give their colour, their colour, grey, their colour; neighbours share no entry twice; 257 codes, a code given twice and a wrong colour are refused.
- [x] **Step 2: Run, implement, run.**
- [x] **Step 3: Failing test with GDAL:** a tiled file with the codes 1 and 9 and averaged overviews, wider than 2048 pixels. Tiles at level 0, a higher level and from `base.vrt` have only the two colours.
- [x] **Step 4: Implement** with `NoOverviews`, `near` and `Lossless`.
- [x] **Step 5: Failing web tests:** the list with `input type="color"`, the start colours (the 8 colours of ColorBrewer "Dark2", then the same ones lighter), the disabled type with its reason, the legend with "Other".
- [x] **Step 6: Implement. Run all checks. Commit:** `feat: give each code its own colour`

### Task 6 (GEO-38): Show elevation as hillshade

> **Ticket (Story).** As a user, I want to see elevation as light and shadow, so that I can see the shape of the land.
> **Acceptance criteria**
> - I can choose the direction (0–360), the height of the light (0–90) and the exaggeration (0.1–100).
> - No tile borders are visible: a tile differs from one large hillshade by at most 1 of 255.
> - Places without elevation are transparent.
> - The server does not start without `gdaldem`, and names it in the message.

**Interfaces, produces:**

```go
// gdal
type HillshadeOptions struct{ Azimuth, Altitude, Exaggeration, Scale float64 }
func (c Client) Hillshade(ctx context.Context, in Input, dst string, o HillshadeOptions) error
// new in WarpOptions: NoData *float64 (-dstnodata), DataType (-ot)
// domain: DisplayHillshade; Display.Light{Azimuth, Altitude, Exaggeration}
func LatitudeFactor(extent [4]float64) float64 // cosine of the latitude of the centre
```

- [ ] **Step 1: Failing tests of `domain`:** the factor is 1 at the equator and 0.5 at 60°; limits of the three numbers.
- [ ] **Step 2: Failing tests with GDAL:** a plane that falls to the north-west is lighter than one that falls to the south-east; flat land is 181; an internal mask is transparent; the comparison of one tile with a large hillshade; an image with control points; `gdal.Check` names `gdaldem`.
- [ ] **Step 3: Implement** the three commands of the design. The level VRTs are Float32 with one band and `-mask mask,N`, without a lookup table. Temporary files are in the folder of the tile. Zooms from `base.vrt` use `average`. The factor is 1 for an image without a real place.
- [ ] **Step 4: Failing web tests:** two sliders and a number; a request goes out when a slider is released, not before; the keyboard works too.
- [ ] **Step 5: Implement. Run all checks. Commit:** `feat: show elevation as hillshade`

### Task 7 (GEO-39): Check the display settings and update the documents

> **Ticket (Task).** Look at the finished work in the built app, then describe it.
> **Acceptance criteria**
> - The files of section 9 of the requirements and one elevation file were checked in the browser with each type that fits.
> - The time of a full view after a change was measured on the 334 MB image and is in the summary.
> - `REQUIREMENTS.md` has the new story, decisions, API, GDAL commands and `gdaldem`. `README.md` has `gdaldem` and the sources of the colours.
> - The research GEO-31 says that `color-relief` loses masks and is not our method.
> - The last review has no open Critical or Important finding, or the owner accepted it.

- [ ] **Step 1: Documents.** Also move "Choose which bands to show" out of phase 2, tick the design as "Built", and add Matplotlib and ColorBrewer (Apache License 2.0) to the README.
- [ ] **Step 2: Commit:** `docs: describe the display settings`
- [ ] **Step 3: Browser check,** by the session that leads the work: port 8099, an empty `DATA_DIR`. Mouse, keyboard and a window 375 pixels wide. Two layers with different displays. Tile borders of hillshade. The old display stays while the new one loads.
- [ ] **Step 4: Last review, fixes and summary,** as in the skill, part 4.
