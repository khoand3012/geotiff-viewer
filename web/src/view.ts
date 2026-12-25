// The calculations for zoom and pan.

export interface Size {
  width: number
  height: number
}

// scale: screen (CSS) pixels for one image pixel. x, y: the top left corner of
// the image in the frame.
export interface View {
  scale: number
  x: number
  y: number
}

export interface Area {
  x: number
  y: number
  width: number
  height: number
}

export const MAX_SCALE = 8
export const PREVIEW_SIDE = 2048 // same value as the server

// The scale that shows the whole image. A small image is not made larger.
function fitScale(image: Size, frame: Size): number {
  return Math.min(1, frame.width / image.width, frame.height / image.height)
}

// The place of one side of the picture: in the middle when it is not longer than
// the frame, and without empty space at an end when it is longer.
function placeSide(position: number, size: number, frame: number): number {
  if (size <= frame) return (frame - size) / 2
  return Math.min(0, Math.max(frame - size, position))
}

function place({ scale, x, y }: View, image: Size, frame: Size): View {
  return {
    scale,
    x: placeSide(x, image.width * scale, frame.width),
    y: placeSide(y, image.height * scale, frame.height),
  }
}

export function fitView(image: Size, frame: Size): View {
  return place({ scale: fitScale(image, frame), x: 0, y: 0 }, image, frame)
}

// Zooms so that the image point under (px, py) stays there, as far as the edges
// of the picture allow.
export function zoomAt(
  view: View,
  factor: number,
  px: number,
  py: number,
  image: Size,
  frame: Size,
): View {
  const fit = fitScale(image, frame)
  let scale = Math.min(MAX_SCALE, view.scale * factor)
  // A product of rounded numbers can miss a limit by a very small amount.
  if (scale > MAX_SCALE * (1 - 1e-9)) scale = MAX_SCALE
  if (scale < fit * (1 + 1e-9)) return fitView(image, frame)
  const ratio = scale / view.scale
  return place(
    { scale, x: px - (px - view.x) * ratio, y: py - (py - view.y) * ratio },
    image,
    frame,
  )
}

export function moveBy(view: View, dx: number, dy: number, image: Size, frame: Size): View {
  return place({ scale: view.scale, x: view.x + dx, y: view.y + dy }, image, frame)
}

// The first pixel and the number of pixels that are visible on one side.
function visibleSide(position: number, scale: number, image: number, frame: number) {
  const first = Math.min(image - 1, Math.max(0, Math.floor(-position / scale)))
  const end = Math.min(image, Math.ceil((frame - position) / scale))
  return [first, Math.max(1, end - first)]
}

// In whole pixels of the image, and inside the image.
export function visibleArea(view: View, image: Size, frame: Size): Area {
  const [x, width] = visibleSide(view.x, view.scale, image.width, frame.width)
  const [y, height] = visibleSide(view.y, view.scale, image.height, frame.height)
  return { x, y, width, height }
}

// Whether the screen can show more detail than the preview has.
export function needsSharp(view: View, image: Size, pixelRatio: number): boolean {
  const longest = Math.max(image.width, image.height)
  if (longest <= PREVIEW_SIDE) return false
  return view.scale * pixelRatio > PREVIEW_SIDE / longest
}
