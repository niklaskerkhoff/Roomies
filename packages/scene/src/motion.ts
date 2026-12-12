import type { CharacterAction, SceneTile } from './model'
import { noise } from './random'

export interface Pose { x: number; y: number; animation: string }

const WALK_SPEED = 18 // logical pixels per second
const STEP_MS = 9_000 // a walk followed by a rest

/** Position of the feet and animation at a point in time. Pure, so every renderer shows the same. */
export function characterPose(action: CharacterAction, timeMs: number): Pose {
  if (action.type !== 'wander') return { x: action.x, y: action.y, animation: action.type }
  const { seed, area } = action
  const target = (n: number) => ({ x: area.x + noise(seed, 2 * n) * area.width, y: area.y + noise(seed, 2 * n + 1) * area.height })
  // Everybody starts at another moment.
  const time = timeMs + noise(seed, -1) * STEP_MS
  const step = Math.floor(time / STEP_MS)
  const from = target(step)
  const to = target(step + 1)
  const [dx, dy] = [to.x - from.x, to.y - from.y]
  const progress = (((time - step * STEP_MS) / 1000) * WALK_SPEED) / Math.hypot(dx, dy)
  if (progress >= 1) return { x: Math.round(to.x), y: Math.round(to.y), animation: 'idle.down' }
  const animation = Math.abs(dx) >= Math.abs(dy) ? (dx < 0 ? 'walk.left' : 'walk.right') : (dy < 0 ? 'walk.up' : 'walk.down')
  return { x: Math.round(from.x + dx * progress), y: Math.round(from.y + dy * progress), animation }
}

export interface ParticlePreset {
  sprite: string
  count: number
  motion: 'twinkle' | 'drift' | 'buzz'
}

/** Particles of the dirt stages. */
export const PARTICLES: Record<0 | 1 | 2 | 3, ParticlePreset | null> = {
  0: { sprite: 'particle.sparkle', count: 4, motion: 'twinkle' },
  1: null,
  2: { sprite: 'particle.dust', count: 8, motion: 'drift' },
  3: { sprite: 'particle.fly', count: 5, motion: 'buzz' },
}

export interface ParticlePose { x: number; y: number; alpha: number; timeMs: number }

/** Centre of a particle in its tile at a point in time; `timeMs` is the time within its animation. */
export function particlePose(preset: ParticlePreset, tile: Pick<SceneTile, 'seed'>, index: number, timeMs: number): ParticlePose {
  const r = (n: number) => noise(tile.seed, index * 101 + n)
  const seconds = timeMs / 1000
  switch (preset.motion) {
    case 'twinkle': {
      // Shows up for 0.8 s somewhere else every few seconds.
      const period = 2.5 + r(0) * 2
      const time = seconds + r(1) * period
      const round = Math.floor(time / period)
      const age = time - round * period
      return { x: 12 + r(10 + round * 2) * 136, y: 14 + r(11 + round * 2) * 92, alpha: age < 0.8 ? 1 : 0, timeMs: age * 1000 }
    }
    case 'drift': {
      const y = (r(0) * 110 + seconds * (2 + r(1) * 3)) % 110
      return { x: 6 + r(2) * 148 + Math.sin(seconds * 0.5 + r(3) * 6) * 5, y: 5 + y, alpha: 0.75 * Math.min(1, y / 12, (110 - y) / 12), timeMs }
    }
    case 'buzz': {
      const [cx, cy, phase] = [28 + r(0) * 104, 60 + r(1) * 36, r(2) * 6]
      return {
        x: cx + Math.sin(seconds * 2.1 + phase) * 14 + Math.sin(seconds * 7.3 + phase) * 4,
        y: cy + Math.cos(seconds * 2.9 + phase) * 8 + Math.sin(seconds * 9.1) * 2,
        alpha: 1,
        timeMs,
      }
    }
  }
}
