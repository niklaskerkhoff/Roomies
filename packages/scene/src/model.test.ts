import { describe, expect, it } from 'vitest'
import rawManifest from '../../../assets/manifest.json'
import { layoutScene, tileAt } from './layout'
import type { SpriteManifest } from './manifest'
import { buildScene, TILE_HEIGHT, TILE_WIDTH, type SceneInput, type SceneMemberInput, type SceneRoomInput } from './model'
import { characterPose, PARTICLES, particlePose } from './motion'

const manifest = rawManifest as unknown as SpriteManifest
const TEMPLATES = ['kitchen', 'bathroom', 'living', 'hallway', 'bedroom', 'balcony', 'generic']

const room = (id: string, patch: Partial<SceneRoomInput> = {}): SceneRoomInput => ({ id, name: id, template: 'kitchen', stage: 1, cleanedBy: [], ...patch })
const member = (id: string, patch: Partial<SceneMemberInput> = {}): SceneMemberInput => ({ id, name: id, character: null, absence: null, ...patch })
const build = (input: Partial<SceneInput>) => buildScene({ rooms: [], members: [], slot: 0, ...input })

describe('buildScene', () => {
  it('only uses sprites of the manifest', () => {
    const rooms = TEMPLATES.flatMap((template) => ([0, 1, 2, 3] as const).map((stage) =>
      room(`${template}${stage}`, { template, stage, cleanedBy: template === 'living' ? ['a'] : [] })))
    const { tiles } = build({ rooms, members: [member('a'), member('b', { absence: { returnsOn: null } })] })
    const keys = tiles.flatMap((t) => [...t.layers, ...(t.particles ? [t.particles.sprite] : []), ...t.characters.flatMap((c) => c.layers.map((l) => l.sprite))])
    expect(keys).toContain('char.prop.broom')
    expect(keys).toContain('char.prop.suitcase')
    expect(keys.filter((key) => !manifest.sprites[key])).toEqual([])
  })

  it('adds dirt and particles per stage', () => {
    const { tiles } = build({ rooms: ([0, 1, 2, 3] as const).map((stage) => room(`${stage}`, { stage })) })
    expect(tiles.map((t) => [t.layers.length, t.particles?.motion])).toEqual([[1, 'twinkle'], [1, undefined], [2, 'drift'], [2, 'buzz']])
    expect(tiles[3]!.layers[1]).toBe('room.kitchen.dirt.3')
  })

  it('spreads present members evenly and shows absent ones at the bus stop', () => {
    const members = ['a', 'b', 'c', 'd', 'e'].map((id) => member(id, id === 'c' ? { absence: { returnsOn: '2026-03-20' } } : {}))
    for (let slot = 0; slot < 50; slot++) {
      const { tiles } = build({ rooms: [room('r1'), room('r2')], members, slot })
      expect(tiles.map((t) => [t.kind, t.characters.length])).toEqual([['room', 2], ['room', 2], ['outside', 1]])
      expect(tiles[2]!.characters[0]).toMatchObject({ id: 'c', action: { type: 'away' }, returnsOn: '2026-03-20' })
    }
  })

  it('is deterministic, does not depend on the member order and changes rooms over time', () => {
    const rooms = [room('r1'), room('r2'), room('r3')]
    const members = [member('a'), member('b')]
    expect(build({ rooms, members })).toEqual(build({ rooms, members: [...members].reverse() }))
    const places = Array.from({ length: 20 }, (_, slot) => build({ rooms, members, slot }).tiles.findIndex((t) => t.characters.some((c) => c.id === 'a')))
    expect(new Set(places).size).toBe(3)
  })

  it('shows members cleaning where they just completed a task', () => {
    const rooms = [room('r1'), room('r2', { cleanedBy: ['a', 'away'] })]
    const { tiles } = build({ rooms, members: [member('a'), member('away', { absence: { returnsOn: null } })] })
    expect(tiles[1]!.characters).toMatchObject([{ id: 'a', action: { type: 'clean' } }])
    expect(tiles[2]!.characters).toMatchObject([{ id: 'away', returnsOn: null }])
  })

  it('copes with empty flats and crowds', () => {
    expect(build({ members: [member('a')] }).tiles).toEqual([])
    const crowd = Array.from({ length: 12 }, (_, i) => member(`m${i}`, { absence: { returnsOn: null } }))
    const xs = build({ members: crowd }).tiles[0]!.characters.map((c) => characterPose(c.action, 0).x)
    expect(Math.min(...xs)).toBeGreaterThanOrEqual(8)
    expect(Math.max(...xs)).toBeLessThanOrEqual(TILE_WIDTH - 8)
    expect(new Set(xs).size).toBe(12)
  })

  it('can be serialized', () => {
    const model = build({ rooms: [room('r1', { stage: 3 })], members: [member('a'), member('b', { absence: { returnsOn: null } })] })
    expect(JSON.parse(JSON.stringify(model))).toEqual(model)
  })
})

describe('motion', () => {
  const area = { x: 10, y: 80, width: 100, height: 30 }

  it('lets characters walk within their area without jumps', () => {
    const animations = new Set<string>()
    let last = characterPose({ type: 'wander', seed: 42, area }, 0)
    for (let time = 0; time < 300_000; time += 50) {
      const pose = characterPose({ type: 'wander', seed: 42, area }, time)
      expect(pose.x).toBeGreaterThanOrEqual(10)
      expect(pose.x).toBeLessThanOrEqual(110)
      expect(pose.y).toBeGreaterThanOrEqual(80)
      expect(pose.y).toBeLessThanOrEqual(110)
      expect(Math.hypot(pose.x - last.x, pose.y - last.y)).toBeLessThan(3)
      animations.add(pose.animation)
      last = pose
    }
    expect([...animations].sort()).toEqual(['idle.down', 'walk.down', 'walk.left', 'walk.right', 'walk.up'])
  })

  it('keeps particles inside the tile', () => {
    for (const preset of Object.values(PARTICLES)) {
      if (!preset) continue
      for (let i = 0; i < preset.count; i++) {
        for (let time = 0; time < 120_000; time += 333) {
          const p = particlePose(preset, { seed: 7 }, i, time)
          expect(p.x >= 0 && p.x <= TILE_WIDTH && p.y >= 0 && p.y <= TILE_HEIGHT && p.alpha >= 0 && p.alpha <= 1).toBe(true)
        }
      }
    }
  })
})

describe('layoutScene', () => {
  it.each([
    ['small phone', 360, 3, 6, 2, 3],
    ['iPhone SE', 375, 2, 6, 2, 2],
    ['Pixel', 412, 2.625, 6, 2, 3],
    ['single room', 375, 2, 1, 1, 4],
    ['desktop', 520, 1, 6, 3, 1],
    ['tiny', 100, 1, 4, 1, 1],
  ])('fits %s', (_, width, ratio, count, columns, scale) => {
    const layout = layoutScene(count, width, ratio)
    expect([layout.columns, layout.scale]).toEqual([columns, scale])
    expect(layout.tiles).toHaveLength(count)
    if (width > 168) expect(layout.width * layout.scale).toBeLessThanOrEqual(width * ratio)
  })

  it('finds the tile at a point', () => {
    const layout = layoutScene(3, 375, 2)
    layout.tiles.forEach((t, i) => expect(tileAt(layout, t.x + 5, t.y + 5)).toBe(i))
    expect(tileAt(layout, 1, 1)).toBe(-1)
    expect(tileAt(layout, layout.width - 10, layout.height - 10)).toBe(-1)
  })
})
