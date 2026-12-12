import { describe, expect, it } from 'vitest'
import rawManifest from '../../../assets/manifest.json'
import { ACCESSORIES, BOTTOMS, characterLayers, DEFAULT_CHARACTER, HAIR_STYLES, randomCharacter, TOPS } from './character'
import { frameAt, type SpriteManifest } from './manifest'

const manifest = rawManifest as unknown as SpriteManifest

describe('sprite manifest', () => {
  it('contains every sprite a character can use', () => {
    const keys = ['char.body', 'char.prop.broom', ...HAIR_STYLES, ...ACCESSORIES, ...[...TOPS, ...BOTTOMS].map((l) => l.sprite)]
    expect(keys.filter((key) => !manifest.sprites[key])).toEqual([])
  })

  it('refers to existing sheets only', () => {
    const missing = Object.values(manifest.sprites).filter((s) => !manifest.sheets[s.sheet])
    expect(missing).toEqual([])
  })

  it('cycles through animation frames', () => {
    const { fps, frames } = manifest.sprites['char.body']!.animations['walk.left']!
    const xs = frames.map((_, i) => frameAt(manifest, 'char.body', 'walk.left', (i * 1000) / fps + 1)!.x)
    expect(xs).toEqual(frames.map(([x]) => x))
    expect(frameAt(manifest, 'char.body', 'walk.left', (frames.length * 1000) / fps + 1)!.x).toBe(frames[0]![0])
  })

  it('falls back to the default animation and ignores unknown sprites', () => {
    expect(frameAt(manifest, 'char.body', 'moonwalk')).toEqual(frameAt(manifest, 'char.body'))
    expect(frameAt(manifest, 'char.tail')).toBeUndefined()
  })
})

describe('characters', () => {
  it('stacks layers from body to accessory', () => {
    const sprites = characterLayers({ ...DEFAULT_CHARACTER, accessory: 1 }).map((l) => l.sprite)
    expect(sprites).toEqual(['char.body', 'char.bottom.00', 'char.top.00', 'char.hair.00', 'char.accessory.01'])
    expect(characterLayers(DEFAULT_CHARACTER)).toHaveLength(4)
  })

  it('survives indices unknown to this version', () => {
    expect(characterLayers({ ...DEFAULT_CHARACTER, skin: 99, top: 99, bottom: 99, accessory: 99 })).toHaveLength(5)
  })

  it('creates valid random characters at both ends of the range', () => {
    for (const value of [0, 0.999999]) {
      expect(characterLayers(randomCharacter(() => value)).every((l) => l.sprite && l.tint)).toBe(true)
    }
  })
})
