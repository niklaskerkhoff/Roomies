// App icon: a small house with lit windows, and everything derived from it.
import { Canvas } from './canvas.mjs'

const HOUSE = [
  '................',
  '.......oo.......',
  '......orro.oo...',
  '.....orrrroro...',
  '....orrrrrrro...',
  '...orrrrrrrro...',
  '..orrrrrrrrrro..',
  '.orrrrrrrrrrrro.',
  '.oooooooooooooo.',
  '..owwwwwwwwwwo..',
  '..owyywwwwyywo..',
  '..owyywddwyywo..',
  '..owwwwddwwwwo..',
  '..owwwwdkwwwwo..',
  '..owwwwddwwwwo..',
  '..oooooooooooo..',
]
const PALETTE = { o: '#3b2a3a', r: '#d9583b', w: '#fff4dc', y: '#f2b84b', d: '#7a4b2a', k: '#f2b84b' }

const TEAL = '#6fa8a0'
const CHECKLIST = [
  '................',
  '..oooooooooooo..',
  '..owwwwwwwwwwo..',
  '..owwwwwwgwwwo..',
  '..owgwwwgwwwwo..',
  '..owwgwgwwwwwo..',
  '..owwwgwwwwwwo..',
  '..owwwwwwwwwwo..',
  '..owllllllllwo..',
  '..owwwwwwwwwwo..',
  '..owllllllllwo..',
  '..owwwwwwwwwwo..',
  '..owlllllwwwwo..',
  '..owwwwwwwwwwo..',
  '..oooooooooooo..',
  '................',
]
const BAG = [
  '................',
  '.....oooooo.....',
  '....oo....oo....',
  '....o......o....',
  '..oooooooooooo..',
  '..orrrrrrrrrro..',
  '..orrrrrrrrrro..',
  '..orrrwrrwrrro..',
  '..orrrwrrwrrro..',
  '..orrrwwwwrrro..',
  '..orrrrrrrrrro..',
  '..orrrrrrrrrro..',
  '..orrrrrrrrrro..',
  '..orrrrrrrrrro..',
  '..oooooooooooo..',
  '................',
]
const MORE_COLORS = { ...PALETTE, g: '#3d7345', l: '#c9b28a' }

/** Scales art by a whole number, so that every pixel stays crisp. */
function draw(canvas, rows, palette, padding = 0) {
  const { width, height } = canvas
  const scale = Math.max(1, Math.floor((Math.min(width, height) * (1 - 2 * padding)) / 16))
  const at = (size) => Math.floor((size - 16 * scale) / 2)
  return canvas.blit(new Canvas(16, 16).art(0, 0, rows, palette), at(width), at(height), { scale })
}

export const icon = (size, { padding }) => draw(new Canvas(size, size).fill(TEAL), HOUSE, PALETTE, padding)
export const shortcutTasks = (size) => draw(new Canvas(size, size).fill(TEAL), CHECKLIST, MORE_COLORS, 0.08)
export const shortcutShopping = (size) => draw(new Canvas(size, size).fill(TEAL), BAG, MORE_COLORS, 0.08)

/** Only the opacity matters: the system chooses the colour. Windows and door are holes. */
export const monochrome = (size) => draw(new Canvas(size, size), HOUSE, { o: '#ffffff', r: '#ffffff', w: '#ffffff' }, 0.2)

/** Start screen of iOS in the colours of the one that Android creates from the manifest. */
export const splash = (width, height) => draw(new Canvas(width, height).fill('#3c3a5c'), HOUSE, PALETTE, 0.33)

/** Favicon for old browsers; the images inside are PNGs. */
export function favicon(sizes) {
  const images = sizes.map((size) => draw(new Canvas(size, size), HOUSE, PALETTE).png())
  const header = Buffer.alloc(6 + 16 * images.length)
  header.writeUInt16LE(1, 2)
  header.writeUInt16LE(images.length, 4)
  let offset = header.length
  images.forEach((png, i) => {
    const at = 6 + 16 * i
    header.set([sizes[i], sizes[i]], at)
    header.writeUInt16LE(1, at + 4)
    header.writeUInt16LE(32, at + 6)
    header.writeUInt32LE(png.length, at + 8)
    header.writeUInt32LE(offset, at + 12)
    offset += png.length
  })
  return Buffer.concat([header, ...images])
}

export function faviconSvg() {
  const pixels = HOUSE.flatMap((row, y) => [...row.matchAll(/([a-z])\1*/g)].map((run) =>
    `<path fill="${PALETTE[run[1]]}" d="M${run.index} ${y}h${run[0].length}v1h-${run[0].length}z"/>`))
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" shape-rendering="crispEdges">${pixels.join('')}</svg>\n`
}
