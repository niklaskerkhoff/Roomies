import { characterLayers, DEFAULT_CHARACTER, type CharacterConfig, type CharacterLayer } from './character'
import { PARTICLES, type ParticlePreset } from './motion'
import { hash } from './random'

/** Size of every tile in logical pixels. */
export const TILE_WIDTH = 160
export const TILE_HEIGHT = 120

/** Where characters walk, in logical pixels of a tile. Points are the position of the feet. */
export interface Area { x: number; y: number; width: number; height: number }
const FLOOR: Area = { x: 14, y: 88, width: 132, height: 28 }

/** What a character does. Motion is a function of time, see characterPose. */
export type CharacterAction =
  | { type: 'wander'; seed: number; area: Area }
  | { type: 'clean'; x: number; y: number }
  | { type: 'away'; x: number; y: number }

export interface SceneCharacter {
  id: string
  name: string
  /** Sprites from back to front, including props such as a broom. */
  layers: CharacterLayer[]
  action: CharacterAction
  /** Shown in a speech bubble: the day of return, null if it is open. Undefined without a bubble. */
  returnsOn?: string | null
}

/** One picture of the scene: a room, or the bus stop for everyone who is away. */
export interface SceneTile {
  id: string
  kind: 'room' | 'outside'
  title: string
  /** Sprite keys from back to front. */
  layers: string[]
  particles: ParticlePreset | null
  seed: number
  characters: SceneCharacter[]
}

/** Complete, serializable description of a scene. Renderers only draw it. */
export interface SceneModel {
  tiles: SceneTile[]
}

/** Draws scene models with some graphics library on a platform specific target. */
export interface SceneRenderer<Target = unknown> {
  mount(target: Target): void
  update(model: SceneModel): void
  destroy(): void
}

export interface SceneRoomInput {
  id: string
  name: string
  template: string
  stage: 0 | 1 | 2 | 3
  /** Members who completed a task here a moment ago; they are shown cleaning. */
  cleanedBy: string[]
}

export interface SceneMemberInput {
  id: string
  name: string
  character: CharacterConfig | null
  /** Set while the member is away. */
  absence: { returnsOn: string | null } | null
}

export interface SceneInput {
  rooms: SceneRoomInput[]
  members: SceneMemberInput[]
  /** Members change rooms whenever this number changes, e.g. every hour. */
  slot: number
}

const PROP_TINT = '#ffffff'

export function buildScene({ rooms, members, slot }: SceneInput): SceneModel {
  const tiles = rooms.map((room): SceneTile => ({
    id: room.id,
    kind: 'room',
    title: room.name,
    layers: [`room.${room.template}.base`, ...(room.stage >= 2 ? [`room.${room.template}.dirt.${room.stage}`] : [])],
    particles: PARTICLES[room.stage],
    seed: hash(room.id),
    characters: [],
  }))

  const character = (m: SceneMemberInput, action: CharacterAction, prop?: string): SceneCharacter => ({
    id: m.id,
    name: m.name,
    layers: [...characterLayers(m.character ?? DEFAULT_CHARACTER), ...(prop ? [{ sprite: prop, tint: PROP_TINT }] : [])],
    action,
  })

  const sorted = [...members].sort((a, b) => (a.id < b.id ? -1 : 1))
  const present = sorted.filter((m) => !m.absence)
  if (tiles.length > 0) {
    const cleaning = new Set<string>()
    for (const m of present) {
      const index = rooms.findIndex((r) => r.cleanedBy.includes(m.id))
      if (index < 0) continue
      const tile = tiles[index]!
      tile.characters.push(character(m, { type: 'clean', x: 48 + (tile.characters.length % 4) * 24, y: 104 }, 'char.prop.broom'))
      cleaning.add(m.id)
    }
    // Spread the others evenly, so that nobody drowns in a crowd.
    const capacity = Math.ceil(present.length / tiles.length)
    for (const m of present.filter((p) => !cleaning.has(p.id))) {
      let index = hash(`${m.id}/${slot}`) % tiles.length
      while (tiles[index]!.characters.length >= capacity && tiles.some((t) => t.characters.length < capacity)) index = (index + 1) % tiles.length
      tiles[index]!.characters.push(character(m, { type: 'wander', seed: hash(m.id), area: FLOOR }))
    }
  }

  const away = sorted.filter((m) => m.absence)
  if (away.length > 0) {
    const gap = Math.min(36, 120 / away.length)
    tiles.push({
      id: 'outside',
      kind: 'outside',
      title: '',
      layers: ['outside.busstop'],
      particles: null,
      seed: 0,
      characters: away.map((m, i) => ({
        ...character(m, { type: 'away', x: Math.round(TILE_WIDTH / 2 + (i - (away.length - 1) / 2) * gap), y: 98 }, 'char.prop.suitcase'),
        returnsOn: m.absence!.returnsOn,
      })),
    })
  }
  return { tiles }
}
