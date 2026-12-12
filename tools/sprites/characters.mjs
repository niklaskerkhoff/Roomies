// Character layers: greyscale sprites that the renderer tints. One row per sprite,
// one column per animation frame.
import { Canvas } from './canvas.mjs'

const W = 16
const H = 24
const LIGHT = '#ffffff'
const SHADE = '#cfcfd6'
const DARK = '#8a8a96'
const LINE = '#4a4152'

/** Animations with the pose of each frame. `step`: 0/2 standing, 1 left foot up, 3 right foot up. */
const walk = (dir) => [0, 1, 2, 3].map((step) => ({ dir, step, bob: step % 2 }))
const ANIMATIONS = {
  'idle.down': { fps: 2, poses: [{ dir: 'down', step: 0, bob: 0 }, { dir: 'down', step: 0, bob: 1 }] },
  'walk.down': { fps: 7, poses: walk('down') },
  'walk.left': { fps: 7, poses: walk('left') },
  'walk.right': { fps: 7, poses: walk('right') },
  'walk.up': { fps: 7, poses: walk('up') },
  clean: { fps: 4, poses: [{ dir: 'down', step: 0, bob: 0, sweep: 0 }, { dir: 'down', step: 0, bob: 1, sweep: 1 }] },
  away: { fps: 1, poses: [{ dir: 'down', step: 0, bob: 0, away: true }, { dir: 'down', step: 0, bob: 1, away: true }] },
}

/** Adds a dark outline around everything drawn so far. */
function outline(c) {
  const solid = (x, y) => x >= 0 && y >= 0 && x < c.width && y < c.height && c.data[(y * c.width + x) * 4 + 3] > 0
  const edge = []
  for (let y = 0; y < c.height; y++)
    for (let x = 0; x < c.width; x++)
      if (!solid(x, y) && (solid(x - 1, y) || solid(x + 1, y) || solid(x, y - 1) || solid(x, y + 1))) edge.push([x, y])
  for (const [x, y] of edge) c.px(x, y, LINE)
  return c
}

// All draw functions work for the directions down, up and right; left is mirrored.
// `y` is the vertical offset of the upper body (bobbing).

function body(c, { dir, step, bob: y }) {
  const side = dir === 'right'
  // legs
  const lift = (leg) => (step === leg ? 1 : 0)
  if (side) {
    c.rect(step === 1 ? 5 : 6, 17, 2, 5 - lift(1), SHADE).rect(step === 3 ? 9 : 8, 17, 2, 5 - lift(3), LIGHT)
  } else {
    c.rect(5, 17, 2, 5 - lift(1), LIGHT).rect(9, 17, 2, 5 - lift(3), LIGHT)
  }
  // torso and hands
  c.rect(side ? 6 : 5, 11 + y, side ? 4 : 6, 7, LIGHT)
  if (side) c.rect(7, 16 + y, 2, 1, LIGHT)
  else c.rect(4, 16 + y, 1, 1, LIGHT).rect(11, 16 + y, 1, 1, LIGHT)
  // head
  c.rect(4, 3 + y, 8, 8, LIGHT).rect(4, 10 + y, 8, 1, SHADE)
  for (const [x, yy] of [[4, 3], [11, 3], [4, 10], [11, 10]]) c.px(x, yy + y, null)
  outline(c)
  if (dir === 'down') c.rect(6, 7 + y, 1, 2, LINE).rect(9, 7 + y, 1, 2, LINE).px(5, 9 + y, DARK).px(10, 9 + y, DARK)
  if (side) c.rect(10, 7 + y, 1, 2, LINE)
}

const HAIR = [
  // 00 short
  (c, dir, y) => {
    c.rect(4, 2 + y, 8, 3, LIGHT).rect(4, 5 + y, 1, 2, LIGHT).rect(5, 4 + y, 6, 1, SHADE)
    if (dir === 'down') c.rect(11, 5 + y, 1, 2, LIGHT)
    if (dir === 'right') c.rect(4, 5 + y, 3, 3, LIGHT)
    if (dir === 'up') c.rect(4, 5 + y, 8, 4, LIGHT).rect(5, 8 + y, 6, 1, SHADE)
  },
  // 01 bob
  (c, dir, y) => {
    c.rect(4, 2 + y, 8, 3, LIGHT).rect(3, 4 + y, 2, 7, LIGHT).rect(3, 10 + y, 2, 1, SHADE)
    if (dir === 'down') c.rect(11, 4 + y, 2, 7, LIGHT).rect(11, 10 + y, 2, 1, SHADE).rect(5, 5 + y, 3, 1, LIGHT)
    if (dir === 'right') c.rect(3, 4 + y, 5, 7, LIGHT).rect(3, 10 + y, 5, 1, SHADE)
    if (dir === 'up') c.rect(3, 4 + y, 10, 7, LIGHT).rect(3, 10 + y, 10, 1, SHADE)
  },
  // 02 spiky
  (c, dir, y) => {
    c.rect(4, 3 + y, 8, 2, LIGHT)
    for (const x of [4, 6, 8, 10]) c.rect(x, 1 + y, 1, 2, LIGHT).px(x + 1, 2 + y, SHADE)
    c.rect(4, 5 + y, 1, 2, LIGHT)
    if (dir === 'down') c.rect(11, 5 + y, 1, 2, LIGHT).px(7, 5 + y, LIGHT)
    if (dir === 'right') c.rect(4, 5 + y, 2, 3, LIGHT)
    if (dir === 'up') c.rect(4, 5 + y, 8, 4, LIGHT).rect(5, 8 + y, 6, 1, SHADE)
  },
  // 03 bun
  (c, dir, y) => {
    c.rect(4, 2 + y, 8, 3, LIGHT).rect(6, y, 4, 2, LIGHT).rect(6, 1 + y, 4, 1, SHADE).rect(4, 5 + y, 1, 3, LIGHT)
    if (dir === 'down') c.rect(11, 5 + y, 1, 3, LIGHT)
    if (dir === 'right') c.rect(4, 5 + y, 3, 4, LIGHT)
    if (dir === 'up') c.rect(4, 5 + y, 8, 5, LIGHT)
  },
  // 04 long
  (c, dir, y) => {
    c.rect(4, 2 + y, 8, 3, LIGHT).rect(3, 4 + y, 2, 11, LIGHT).rect(3, 13 + y, 2, 2, SHADE)
    if (dir === 'down') c.rect(11, 4 + y, 2, 11, LIGHT).rect(11, 13 + y, 2, 2, SHADE).rect(8, 5 + y, 3, 1, LIGHT)
    if (dir === 'right') c.rect(3, 4 + y, 5, 10, LIGHT).rect(3, 13 + y, 4, 2, SHADE)
    if (dir === 'up') c.rect(3, 4 + y, 10, 10, LIGHT).rect(3, 13 + y, 10, 2, SHADE)
  },
  // 05 curly
  (c, dir, y) => {
    c.ellipse(7.5, 4 + y, 5.4, 3.6, LIGHT)
    for (const [x, yy] of [[4, 3], [7, 2], [10, 3], [6, 5], [9, 5]]) c.px(x, yy + y, SHADE)
    c.rect(3, 5 + y, 2, 4, LIGHT)
    if (dir === 'down') c.rect(5, 5 + y, 6, 4, null).rect(11, 5 + y, 2, 4, LIGHT)
    if (dir === 'right') c.rect(8, 5 + y, 5, 3, null).rect(3, 5 + y, 4, 5, LIGHT)
    if (dir === 'up') c.rect(3, 5 + y, 10, 5, LIGHT).px(6, 7 + y, SHADE).px(9, 8 + y, SHADE)
  },
]

function torso(c, dir, y, sleeve) {
  if (dir === 'right') {
    c.rect(6, 11 + y, 4, 6, LIGHT).rect(7, 12 + y, 2, sleeve, SHADE)
  } else {
    c.rect(5, 11 + y, 6, 6, LIGHT).rect(4, 12 + y, 1, sleeve, SHADE).rect(11, 12 + y, 1, sleeve, SHADE)
  }
}
const TOPS = [
  // 00 t-shirt
  (c, dir, y) => torso(c, dir, y, 2),
  // 01 hoodie
  (c, dir, y) => {
    torso(c, dir, y, 4)
    if (dir === 'down') c.rect(6, 14 + y, 4, 2, SHADE).rect(7, 11 + y, 2, 1, DARK)
    if (dir === 'up') c.rect(6, 11 + y, 4, 2, SHADE)
  },
  // 02 striped shirt
  (c, dir, y) => {
    torso(c, dir, y, 4)
    const [x, w] = dir === 'right' ? [6, 4] : [5, 6]
    c.rect(x, 12 + y, w, 1, DARK).rect(x, 14 + y, w, 1, DARK)
  },
  // 03 dungarees / apron
  (c, dir, y) => {
    torso(c, dir, y, 2)
    if (dir !== 'right') c.rect(6, 13 + y, 4, 4, DARK).px(6, 11 + y, DARK).px(6, 12 + y, DARK).px(9, 11 + y, DARK).px(9, 12 + y, DARK)
    else c.rect(8, 13 + y, 2, 4, DARK)
  },
]

const legs = (c, { dir, step }, length) => {
  const l = (leg) => Math.min(length, 4 - (step === leg ? 1 : 0))
  if (dir === 'right') {
    c.rect(step === 1 ? 5 : 6, 17, 2, l(1), SHADE).rect(step === 3 ? 9 : 8, 17, 2, l(3), LIGHT).rect(6, 17, 4, 1, LIGHT)
  } else {
    c.rect(5, 17, 2, l(1), LIGHT).rect(9, 17, 2, l(3), LIGHT).rect(5, 17, 6, 1, LIGHT)
  }
}
const BOTTOMS = [
  (c, pose) => legs(c, pose, 4), // 00 trousers
  (c, pose) => legs(c, pose, 2), // 01 shorts
  (c, { dir }) => (dir === 'right' ? c.rect(5, 17, 6, 2, LIGHT) : c.rect(4, 17, 8, 2, LIGHT)).rect(5, 18, 6, 1, SHADE), // 02 skirt
]

// Accessories have their own colours; they are tinted white.
const ACCESSORIES = [
  // 00 glasses
  (c, dir, y) => {
    if (dir === 'down') c.rect(5, 7 + y, 3, 2, '#bfe3f2aa').rect(8, 7 + y, 3, 2, '#bfe3f2aa').rect(4, 6 + y, 8, 1, '#2b2433').px(7, 7 + y, '#2b2433').px(8, 7 + y, '#2b2433')
    if (dir === 'right') c.rect(9, 7 + y, 3, 2, '#bfe3f2aa').rect(6, 6 + y, 6, 1, '#2b2433')
  },
  // 01 cap
  (c, dir, y) => {
    c.rect(4, 1 + y, 8, 3, '#d9583b').rect(4, 3 + y, 8, 1, '#a83e2a').rect(3, 2 + y, 1, 2, '#5e2420').rect(12, 2 + y, 1, 2, '#5e2420').rect(4, y, 8, 1, '#5e2420')
    if (dir === 'down') c.rect(4, 4 + y, 8, 1, '#5e2420')
    if (dir === 'right') c.rect(10, 4 + y, 5, 1, '#5e2420')
  },
  // 02 headphones
  (c, dir, y) => {
    c.rect(4, 1 + y, 8, 1, '#2b2433')
    if (dir === 'right') c.rect(6, 2 + y, 2, 4, '#2b2433').rect(5, 6 + y, 4, 4, '#52b0a8').rect(6, 7 + y, 2, 2, '#2b2433')
    else c.rect(3, 2 + y, 1, 4, '#2b2433').rect(12, 2 + y, 1, 4, '#2b2433').rect(2, 6 + y, 2, 4, '#52b0a8').rect(12, 6 + y, 2, 4, '#52b0a8')
  },
  // 03 scarf
  (c, dir, y) => {
    c.rect(4, 11 + y, 8, 2, '#f2b84b').rect(4, 12 + y, 8, 1, '#c98a2b')
    if (dir === 'down') c.rect(9, 13 + y, 2, 3, '#f2b84b').rect(9, 15 + y, 2, 1, '#c98a2b')
    if (dir === 'right') c.rect(5, 13 + y, 2, 3, '#f2b84b')
  },
  // 04 flower
  (c, dir, y) => {
    const x = dir === 'right' ? 6 : dir === 'up' ? 4 : 11
    for (const [dx, dy] of [[0, -1], [0, 1], [-1, 0], [1, 0]]) c.px(x + dx, 3 + y + dy, '#f28ab2')
    c.px(x, 3 + y, '#f2d34b')
  },
]

const shape = (draw) => (c, pose) => outline((draw(c, pose.dir, pose.bob), c))
const LAYERS = {
  'char.body': body,
  ...Object.fromEntries(HAIR.map((d, i) => [`char.hair.0${i}`, shape(d)])),
  ...Object.fromEntries(TOPS.map((d, i) => [`char.top.0${i}`, shape(d)])),
  ...Object.fromEntries(BOTTOMS.map((d, i) => [`char.bottom.0${i}`, (c, pose) => outline((d(c, pose), c))])),
  ...Object.fromEntries(ACCESSORIES.map((d, i) => [`char.accessory.0${i}`, (c, pose) => d(c, pose.dir, pose.bob)])),
  // The broom is only visible while cleaning.
  'char.prop.broom': (c, { sweep, bob }) => {
    if (sweep === undefined) return
    const foot = sweep === 0 ? 13 : 10
    c.line(12, 10 + bob, foot, 20, '#b07a45').rect(foot - 1, 19, 4, 1, '#7a4b2a').rect(foot - 2, 20, 5, 3, '#e8c25a').rect(foot - 2, 22, 5, 1, '#b98f35')
  },
  // The suitcase stands next to travellers.
  'char.prop.suitcase': (c, { away }) => {
    if (away) c.rect(11, 14, 4, 1, LINE).px(11, 15, LINE).px(14, 15, LINE).box(10, 16, 6, 7, '#b5634a', LINE).rect(11, 19, 4, 1, '#7d3f2f')
  },
}

export function characters() {
  const columns = Object.values(ANIMATIONS).reduce((n, a) => n + a.poses.length, 0)
  const keys = Object.keys(LAYERS)
  const sheet = new Canvas(columns * W, keys.length * H)
  const sprites = {}
  keys.forEach((key, row) => {
    let column = 0
    const animations = {}
    for (const [name, { fps, poses }] of Object.entries(ANIMATIONS)) {
      animations[name] = { fps, frames: poses.map((_, i) => [(column + i) * W, row * H]) }
      for (const pose of poses) {
        const cell = new Canvas(W, H)
        const left = pose.dir === 'left'
        LAYERS[key](cell, left ? { ...pose, dir: 'right' } : pose)
        sheet.blit(cell, column * W, row * H, { flipX: left })
        column++
      }
    }
    sprites[key] = { sheet: 'characters', size: [W, H], animations: { default: animations['idle.down'], ...animations } }
  })
  return { sheet, sprites }
}
