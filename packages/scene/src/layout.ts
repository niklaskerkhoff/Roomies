import { TILE_HEIGHT, TILE_WIDTH } from './model'

/** Thickness of the walls around tiles in logical pixels. */
export const WALL = 4
const MIN_TILE_WIDTH = 135 // in density independent pixels
const GOOD_COVERAGE = 0.75

export interface SceneLayout {
  /** Physical pixels per logical pixel, always an integer to keep pixels square. */
  scale: number
  columns: number
  /** Size in logical pixels. */
  width: number
  height: number
  /** Top left corners of the tiles in logical pixels. */
  tiles: { x: number; y: number }[]
}

/**
 * Arranges tiles in a grid: as many columns as possible while tiles stay recognizable
 * and integer scaling leaves little unused space.
 */
export function layoutScene(count: number, availableWidth: number, pixelRatio: number): SceneLayout {
  const physical = availableWidth * pixelRatio
  const option = (columns: number) => {
    const width = columns * (TILE_WIDTH + WALL) + WALL
    const scale = Math.max(1, Math.floor(physical / width))
    return { columns, width, scale, coverage: (width * scale) / physical, tile: (TILE_WIDTH * scale) / pixelRatio }
  }
  const options = Array.from({ length: Math.max(1, Math.min(count, 4)) }, (_, i) => option(i + 1))
    .filter((o, i) => i === 0 || o.coverage <= 1)
  const good = options.filter((o) => o.tile >= MIN_TILE_WIDTH && o.coverage >= GOOD_COVERAGE)
  const best = good.at(-1) ?? options.reduce((a, b) => (b.coverage > a.coverage ? b : a))
  return {
    scale: best.scale,
    columns: best.columns,
    width: best.width,
    height: Math.ceil(count / best.columns) * (TILE_HEIGHT + WALL) + WALL,
    tiles: Array.from({ length: count }, (_, i) => ({
      x: WALL + (i % best.columns) * (TILE_WIDTH + WALL),
      y: WALL + Math.floor(i / best.columns) * (TILE_HEIGHT + WALL),
    })),
  }
}

/** Index of the tile at a position in logical pixels, -1 for none. */
export function tileAt(layout: SceneLayout, x: number, y: number): number {
  return layout.tiles.findIndex((t) => x >= t.x && x < t.x + TILE_WIDTH && y >= t.y && y < t.y + TILE_HEIGHT)
}
