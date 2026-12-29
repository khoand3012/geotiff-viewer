// The server's limit is a whole number of MB.
export const limitText = (bytes: number) => `${bytes / 1_000_000} MB`

// What the two upload buttons say about the file.
export const fileHint = (maxBytes: number | null) =>
  `GeoTIFF file (.tif or .tiff${maxBytes === null ? '' : `, up to ${limitText(maxBytes)}`})`

// These checks save the user a long upload. The server's own checks protect
// the app. The size check matters most: the server closes the connection for a
// file that is too large, and the browser may then show only a network error.
// Without a known limit (null), only the server checks the size.
export function problemWith(file: File, maxBytes: number | null): string | null {
  if (!/\.tiff?$/i.test(file.name)) return 'Choose a .tif or .tiff file.'
  if (file.size === 0) return 'This file is empty.'
  if (maxBytes !== null && file.size > maxBytes) {
    return `The file is too large. The limit is ${limitText(maxBytes)}.`
  }
  return null
}

// Decimal units, like the limit.
export function fileSize(bytes: number): string {
  if (bytes < 1000) return `${bytes} B`
  if (bytes < 1_000_000) return `${(bytes / 1000).toFixed(1)} kB`
  return `${(bytes / 1_000_000).toFixed(1)} MB`
}
