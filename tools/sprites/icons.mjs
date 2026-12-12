// App icon: a small house with lit windows.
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

export function icon(size, { padding }) {
  const c = new Canvas(size, size).rect(0, 0, size, size, '#6fa8a0')
  const scale = Math.floor((size * (1 - 2 * padding)) / 16)
  const offset = Math.floor((size - 16 * scale) / 2)
  return c.blit(new Canvas(16, 16).art(0, 0, HOUSE, PALETTE), offset, offset, { scale })
}
