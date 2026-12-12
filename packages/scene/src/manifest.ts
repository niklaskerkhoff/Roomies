/** Sprite manifest (`assets/manifest.json`). Swapping the art means replacing files and manifest only. */
export interface SpriteManifest {
  version: number
  /** Sheet name to image path, relative to the manifest. */
  sheets: Record<string, string>
  sprites: Record<string, Sprite>
}

export interface Sprite {
  sheet: string
  size: [width: number, height: number]
  animations: Record<string, SpriteAnimation>
  /** Border width for 9-slice sprites. */
  slice?: number
}

export interface SpriteAnimation {
  /** 0 for a still image. */
  fps: number
  /** Top left corner of every frame in the sheet. */
  frames: [x: number, y: number][]
}

export interface FrameRect {
  sheet: string
  x: number
  y: number
  width: number
  height: number
}

/**
 * Returns the frame to draw at a point in time, or undefined for unknown sprites.
 * Unknown animations fall back to `default`, so asset packs may support only a subset.
 */
export function frameAt(manifest: SpriteManifest, key: string, animation = 'default', timeMs = 0): FrameRect | undefined {
  const sprite = manifest.sprites[key]
  const anim = sprite?.animations[animation] ?? sprite?.animations.default
  if (!sprite || !anim) return undefined
  const index = anim.fps > 0 ? Math.floor((timeMs / 1000) * anim.fps) % anim.frames.length : 0
  const [x, y] = anim.frames[index] ?? [0, 0]
  return { sheet: sprite.sheet, x, y, width: sprite.size[0], height: sprite.size[1] }
}
