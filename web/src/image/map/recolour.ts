// The colours of the classes in the picture of a parcel.
const CLASSES = 4

// The server writes a PNG with a table of 5 colours: transparent and the four
// classes. It comes right after the header, at these places.
const SIGNATURE = '\x89PNG\r\n\x1a\n'
const TABLE = 33 // its length, then its name, its colours and its check number
const COLOURS = TABLE + 8
const CHECK = COLOURS + 3 * (1 + CLASSES)
const HEAD = CHECK + 4 // a multiple of 3, so that base64 can be cut there
const HEAD_TEXT = (HEAD / 3) * 4

// The check number of PNG.
function crc32(bytes: Uint8Array): number {
  let crc = ~0
  for (const byte of bytes) {
    crc ^= byte
    for (let bit = 0; bit < 8; bit++) crc = (crc >>> 1) ^ (crc & 1 ? 0xedb88320 : 0)
  }
  return ~crc >>> 0
}

// The picture with other colours for the classes. The pixels are not touched, so
// no class can move or mix. A picture that is not as expected stays as it is.
export function recolour(png: string, colours: string[]): string {
  if (png.length < HEAD_TEXT) return png
  let head: string
  try {
    head = atob(png.slice(0, HEAD_TEXT))
  } catch {
    return png
  }
  const bytes = Uint8Array.from(head, (char) => char.charCodeAt(0))
  const view = new DataView(bytes.buffer)
  if (
    !head.startsWith(SIGNATURE) ||
    head.slice(TABLE + 4, COLOURS) !== 'PLTE' ||
    view.getUint32(TABLE) !== CHECK - COLOURS
  ) {
    return png
  }
  colours.forEach((colour, i) => {
    const value = parseInt(colour.slice(1), 16)
    bytes.set([value >> 16, (value >> 8) & 255, value & 255], COLOURS + 3 * (i + 1))
  })
  view.setUint32(CHECK, crc32(bytes.subarray(TABLE + 4, CHECK)))
  return btoa(String.fromCharCode(...bytes)) + png.slice(HEAD_TEXT)
}
