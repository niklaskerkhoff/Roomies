import type { FrameRect, SpriteManifest } from '@roomies/scene'

const BASE = '/pixel/'
const EMPTY: SpriteManifest = { version: 1, sheets: {}, sprites: {} }

let manifest = EMPTY
const images = new Map<string, Promise<HTMLImageElement>>()

export const spriteManifest = (): SpriteManifest => manifest
export const sheetUrl = (sheet: string): string => BASE + manifest.sheets[sheet]

/** Loads the manifest and publishes the 9-slice frames as CSS variables. Never rejects. */
export async function loadSprites(): Promise<void> {
  try {
    // Static asset, not part of the API.
    // eslint-disable-next-line no-restricted-globals
    const response = await fetch(`${BASE}manifest.json`)
    if (!response.ok) return
    manifest = (await response.json()) as SpriteManifest
  } catch {
    return // plain borders are used instead, see styles.css
  }
  for (const [key, sprite] of Object.entries(manifest.sprites)) {
    if (!sprite.slice) continue
    const name = `--${key.replaceAll('.', '-')}`
    document.documentElement.style.setProperty(name, `url("${sheetUrl(sprite.sheet)}") ${sprite.slice} fill`)
  }
}

export function loadSheet(sheet: string): Promise<HTMLImageElement> {
  let image = images.get(sheet)
  if (!image) {
    image = new Promise((resolve, reject) => {
      const img = new Image()
      img.onload = () => resolve(img)
      img.onerror = () => {
        images.delete(sheet)
        reject(new Error(`sprite sheet ${sheet} failed to load`))
      }
      img.src = sheetUrl(sheet)
    })
    images.set(sheet, image)
  }
  return image
}

const tinted = new Map<string, HTMLCanvasElement>()

/** Returns a frame multiplied with a colour, cached per frame and colour. */
export function tintedFrame(image: HTMLImageElement, frame: FrameRect, tint: string): HTMLCanvasElement {
  const key = `${frame.sheet}/${frame.x}/${frame.y}/${tint}`
  let canvas = tinted.get(key)
  if (!canvas) {
    canvas = document.createElement('canvas')
    canvas.width = frame.width
    canvas.height = frame.height
    const ctx = canvas.getContext('2d')
    if (ctx) {
      const source = [image, frame.x, frame.y, frame.width, frame.height, 0, 0, frame.width, frame.height] as const
      ctx.drawImage(...source)
      ctx.globalCompositeOperation = 'multiply'
      ctx.fillStyle = tint
      ctx.fillRect(0, 0, frame.width, frame.height)
      // multiply also fills transparent pixels, so cut the shape out again
      ctx.globalCompositeOperation = 'destination-in'
      ctx.drawImage(...source)
    }
    tinted.set(key, canvas)
  }
  return canvas
}
