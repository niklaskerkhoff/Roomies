// Tiny dependency-free pixel canvas with a PNG encoder.
import { deflateSync } from 'node:zlib'

const CRC = Array.from({ length: 256 }, (_, n) => {
  let c = n
  for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1
  return c >>> 0
})
const crc32 = (buf) => {
  let c = 0xffffffff
  for (const b of buf) c = CRC[(c ^ b) & 0xff] ^ (c >>> 8)
  return (c ^ 0xffffffff) >>> 0
}
const chunk = (type, data) => {
  const body = Buffer.concat([Buffer.from(type, 'latin1'), data])
  const out = Buffer.alloc(body.length + 8)
  out.writeUInt32BE(data.length, 0)
  body.copy(out, 4)
  out.writeUInt32BE(crc32(body), body.length + 4)
  return out
}

/** '#rrggbb' or '#rrggbbaa' to [r, g, b, a] */
export const rgba = (hex) => {
  const n = [1, 3, 5, 7].map((i) => parseInt(hex.slice(i, i + 2), 16))
  return [n[0], n[1], n[2], Number.isNaN(n[3]) ? 255 : n[3]]
}

export class Canvas {
  constructor(width, height) {
    this.width = width
    this.height = height
    this.data = Buffer.alloc(width * height * 4)
  }

  /** Draws one pixel with alpha blending. `color` null erases. */
  px(x, y, color) {
    x = Math.round(x)
    y = Math.round(y)
    if (x < 0 || y < 0 || x >= this.width || y >= this.height) return this
    const i = (y * this.width + x) * 4
    if (color === null) {
      this.data.fill(0, i, i + 4)
      return this
    }
    const [r, g, b, a] = rgba(color)
    const da = this.data[i + 3]
    if (a === 255 || da === 0) {
      this.data.set([r, g, b, a], i)
      return this
    }
    const s = a / 255
    const d = (da / 255) * (1 - s)
    const o = s + d
    this.data.set([r, g, b].map((c, k) => Math.round((c * s + this.data[i + k] * d) / o)), i)
    this.data[i + 3] = Math.round(o * 255)
    return this
  }

  /** Fills everything, much faster than rect() for large canvases. */
  fill(color) {
    this.data.fill(Buffer.from(rgba(color)))
    return this
  }

  rect(x, y, w, h, color) {
    for (let j = 0; j < h; j++) for (let i = 0; i < w; i++) this.px(x + i, y + j, color)
    return this
  }

  /** Filled rect with a 1px outline. */
  box(x, y, w, h, fill, outline) {
    this.rect(x, y, w, h, outline)
    return this.rect(x + 1, y + 1, w - 2, h - 2, fill)
  }

  ellipse(cx, cy, rx, ry, color) {
    for (let y = Math.ceil(cy - ry); y <= cy + ry; y++)
      for (let x = Math.ceil(cx - rx); x <= cx + rx; x++)
        if (((x - cx) / rx) ** 2 + ((y - cy) / ry) ** 2 <= 1) this.px(x, y, color)
    return this
  }

  line(x0, y0, x1, y1, color) {
    const n = Math.max(Math.abs(x1 - x0), Math.abs(y1 - y0), 1)
    for (let i = 0; i <= n; i++) this.px(x0 + ((x1 - x0) * i) / n, y0 + ((y1 - y0) * i) / n, color)
    return this
  }

  /** Draws rows of characters using a palette; unknown characters are transparent. */
  art(x, y, rows, palette) {
    rows.forEach((row, j) => [...row].forEach((ch, i) => palette[ch] && this.px(x + i, y + j, palette[ch])))
    return this
  }

  blit(src, dx, dy, { scale = 1, flipX = false } = {}) {
    for (let y = 0; y < src.height; y++)
      for (let x = 0; x < src.width; x++) {
        const i = (y * src.width + (flipX ? src.width - 1 - x : x)) * 4
        if (src.data[i + 3] === 0) continue
        const hex = '#' + [...src.data.subarray(i, i + 4)].map((v) => v.toString(16).padStart(2, '0')).join('')
        this.rect(dx + x * scale, dy + y * scale, scale, scale, hex)
      }
    return this
  }

  png() {
    const raw = Buffer.alloc((this.width * 4 + 1) * this.height)
    for (let y = 0; y < this.height; y++)
      this.data.copy(raw, y * (this.width * 4 + 1) + 1, y * this.width * 4, (y + 1) * this.width * 4)
    const ihdr = Buffer.alloc(13)
    ihdr.writeUInt32BE(this.width, 0)
    ihdr.writeUInt32BE(this.height, 4)
    ihdr.set([8, 6, 0, 0, 0], 8)
    return Buffer.concat([
      Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
      chunk('IHDR', ihdr),
      chunk('IDAT', deflateSync(raw, { level: 9 })),
      chunk('IEND', Buffer.alloc(0)),
    ])
  }
}

/** Deterministic pseudo random numbers, so regenerated sprites do not change. */
export function random(seed) {
  return () => {
    seed = (seed + 0x6d2b79f5) | 0
    let t = Math.imul(seed ^ (seed >>> 15), 1 | seed)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}
