/** Stored character configuration; numbers are indices into the lists below. */
export interface CharacterConfig {
  skin: number
  hair: { style: number; color: string }
  top: number
  bottom: number
  accessory: number | null
}

/** One sprite of a character, multiplied with `tint`. */
export interface CharacterLayer {
  sprite: string
  tint: string
}

const UNTINTED = '#ffffff'

export const SKINS = ['#fbe0c8', '#f2c9a1', '#dba777', '#b97f51', '#8d5a3a', '#5e3b28']
export const HAIR_COLORS = [
  '#2f2730', '#5a3a28', '#7a4b2a', '#b5763a', '#e0b45c', '#f3e2b3', '#c9532f', '#8f9aa8', '#d56a9b', '#5c74c9', '#57a77a',
]
export const HAIR_STYLES = ['char.hair.00', 'char.hair.01', 'char.hair.02', 'char.hair.03', 'char.hair.04', 'char.hair.05']

export const TOPS: CharacterLayer[] = [
  { sprite: 'char.top.00', tint: '#d9583b' },
  { sprite: 'char.top.00', tint: '#f2b84b' },
  { sprite: 'char.top.00', tint: '#f4f1ea' },
  { sprite: 'char.top.01', tint: '#5a9e5a' },
  { sprite: 'char.top.01', tint: '#7d6bb5' },
  { sprite: 'char.top.01', tint: '#4b5468' },
  { sprite: 'char.top.02', tint: '#6fa8dc' },
  { sprite: 'char.top.02', tint: '#e88aa8' },
  { sprite: 'char.top.03', tint: '#52b0a8' },
  { sprite: 'char.top.03', tint: '#e3a15a' },
]
export const BOTTOMS: CharacterLayer[] = [
  { sprite: 'char.bottom.00', tint: '#4a6aa5' },
  { sprite: 'char.bottom.00', tint: '#3f3b4a' },
  { sprite: 'char.bottom.00', tint: '#8a6b4a' },
  { sprite: 'char.bottom.01', tint: '#6fa8dc' },
  { sprite: 'char.bottom.01', tint: '#b5634a' },
  { sprite: 'char.bottom.02', tint: '#a34a6b' },
  { sprite: 'char.bottom.02', tint: '#4f8a6b' },
]
export const ACCESSORIES = [
  'char.accessory.00', 'char.accessory.01', 'char.accessory.02', 'char.accessory.03', 'char.accessory.04',
]

export const DEFAULT_CHARACTER: CharacterConfig = {
  skin: 1, hair: { style: 0, color: HAIR_COLORS[2]! }, top: 0, bottom: 0, accessory: null,
}

const wrap = <T>(list: T[], index: number): T => list[index % list.length]!

/** Layers of a character from back to front. Indices beyond the lists wrap around. */
export function characterLayers(c: CharacterConfig): CharacterLayer[] {
  const layers: CharacterLayer[] = [
    { sprite: 'char.body', tint: wrap(SKINS, c.skin) },
    wrap(BOTTOMS, c.bottom),
    wrap(TOPS, c.top),
    { sprite: wrap(HAIR_STYLES, c.hair.style), tint: c.hair.color },
  ]
  if (c.accessory !== null) layers.push({ sprite: wrap(ACCESSORIES, c.accessory), tint: UNTINTED })
  return layers
}

/** A random character; `random` yields numbers in [0, 1). */
export function randomCharacter(random: () => number): CharacterConfig {
  const pick = (n: number) => Math.floor(random() * n)
  return {
    skin: pick(SKINS.length),
    hair: { style: pick(HAIR_STYLES.length), color: HAIR_COLORS[pick(HAIR_COLORS.length)]! },
    top: pick(TOPS.length),
    bottom: pick(BOTTOMS.length),
    accessory: random() < 0.5 ? null : pick(ACCESSORIES.length),
  }
}
