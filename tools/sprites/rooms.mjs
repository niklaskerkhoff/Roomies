// Room backgrounds (160 x 120) with dirt overlays for stage 2 and 3, plus the bus stop.
// Furniture stands at the back wall; characters walk on the floor in front of it (y > 80).
import { Canvas, random } from './canvas.mjs'

const W = 160
const H = 120
const FLOOR = 66
const INK = '#3b2a3a'

/* ---- building blocks ---- */

const wall = (c, color, trim) => c.rect(0, 0, W, FLOOR, color).rect(0, FLOOR - 4, W, 4, trim).rect(0, FLOOR - 1, W, 1, INK)

function planks(c, light, dark) {
  c.rect(0, FLOOR, W, H - FLOOR, light)
  for (let y = FLOOR + 8, row = 0; y < H; y += 9, row++) {
    c.rect(0, y, W, 1, dark)
    for (let x = (row % 3) * 17 + 9; x < W; x += 51) c.rect(x, y - 8, 1, 8, dark)
  }
  return c
}
function tiles(c, light, dark, size = 10) {
  for (let y = FLOOR, j = 0; y < H; y += size, j++)
    for (let x = 0, i = 0; x < W; x += size, i++) c.rect(x, y, size, size, (i + j) % 2 ? light : dark)
  return c
}
const shadow = (c, x, w, y = FLOOR + 10) => c.rect(x, y, w, 3, '#2b243340')
function windowPane(c, x, y, w, h) {
  c.box(x, y, w, h, '#f7ebd2', INK).rect(x + 2, y + 2, w - 4, h - 4, '#8fd0ee')
  c.rect(x + 2, y + h - 8, w - 4, 6, '#b9e4c0').rect(x + w / 2, y + 2, 1, h - 4, '#f7ebd2').rect(x + 2, y + h / 2, w - 4, 1, '#f7ebd2')
  return c.line(x + 5, y + 9, x + 9, y + 5, '#ffffffaa')
}
function plant(c, x, y, pot = '#c9603b') {
  c.box(x + 2, y + 12, 9, 9, pot, INK).rect(x + 2, y + 12, 9, 2, '#e88a5a')
  for (const [dx, dy, rx, ry] of [[6, 5, 3, 7], [2, 8, 4, 3], [11, 8, 4, 3]]) c.ellipse(x + dx, y + dy, rx, ry, '#3f7d4a')
  return c.ellipse(x + 6, y + 4, 1.5, 4, '#6fb36a').px(x + 2, y + 7, '#6fb36a').px(x + 10, y + 7, '#6fb36a')
}
function picture(c, x, y, w, h, color) {
  return c.box(x, y, w, h, color, '#7a4b2a').rect(x + 2, y + h - 5, w - 4, 3, '#5a9e5a').rect(x + w - 6, y + 3, 2, 2, '#f2d34b')
}
function rug(c, x, y, w, h, color, stripe) {
  return c.rect(x, y, w, h, color).rect(x + 2, y + 2, w - 4, 1, stripe).rect(x + 2, y + h - 3, w - 4, 1, stripe).rect(x, y, 1, h, stripe).rect(x + w - 1, y, 1, h, stripe)
}

/* ---- rooms ---- */

const ROOMS = {
  kitchen(c) {
    wall(c, '#f6dfa4', '#c98a4b')
    for (let x = 0; x < W; x += 12) c.rect(x, 0, 1, FLOOR - 4, '#eccf8c')
    tiles(c, '#f1e6d0', '#dcc9a6')
    // fridge
    shadow(c, 10, 28)
    c.box(10, 22, 26, 54, '#e4eef2', INK).rect(11, 42, 24, 1, INK).rect(31, 30, 2, 8, '#8a9aa8').rect(31, 47, 2, 12, '#8a9aa8').rect(14, 28, 5, 5, '#d9583b').rect(21, 31, 4, 4, '#f2b84b')
    // cupboards and window
    c.box(42, 8, 30, 20, '#b5763a', INK).rect(57, 9, 1, 18, INK).px(54, 20, '#f2d34b').px(60, 20, '#f2d34b')
    windowPane(c, 80, 8, 32, 26)
    c.box(120, 8, 30, 20, '#b5763a', INK).rect(135, 9, 1, 18, INK).px(132, 20, '#f2d34b').px(138, 20, '#f2d34b')
    // counter with sink and stove
    shadow(c, 42, 108)
    c.box(42, 46, 108, 30, '#c98a4b', INK).rect(43, 47, 106, 5, '#e9e2d6').rect(42, 52, 108, 1, INK)
    for (const x of [64, 86, 126]) c.rect(x, 53, 1, 22, INK)
    for (const x of [60, 68, 90]) c.rect(x, 60, 1, 4, '#f2d34b')
    c.rect(86, 48, 20, 3, '#8a9aa8').rect(95, 40, 2, 8, '#8a9aa8').rect(95, 40, 6, 2, '#8a9aa8')
    c.box(127, 46, 22, 30, '#e4eef2', INK).rect(130, 47, 6, 3, INK).rect(140, 47, 6, 3, INK).box(130, 58, 16, 13, '#4b5468', INK).rect(130, 54, 16, 1, '#8a9aa8')
    c.box(128, 37, 10, 9, '#d9583b', INK).rect(125, 39, 3, 2, INK)
    c.box(48, 38, 7, 8, '#6fa8dc', INK).rect(50, 33, 1, 5, '#b07a45').rect(52, 34, 1, 4, '#8a9aa8')
  },
  bathroom(c) {
    wall(c, '#bfe3ea', '#7fb9c9')
    for (let y = 8; y < FLOOR - 4; y += 9) c.rect(0, y, W, 1, '#a9d3dd')
    for (let x = 8; x < W; x += 12) c.rect(x, 0, 1, FLOOR - 4, '#a9d3dd')
    tiles(c, '#e8f1f4', '#9fc4d1', 9)
    // tub with curtain
    c.rect(8, 8, 62, 2, '#8a9aa8')
    for (let x = 8; x < 26; x += 6) c.rect(x, 10, 6, 44, x % 12 ? '#e88aa8' : '#f2a9c0')
    shadow(c, 8, 64)
    c.box(8, 52, 64, 24, '#ffffff', INK).rect(9, 53, 62, 3, '#8fd0ee').rect(9, 71, 62, 4, '#d3dde4').rect(62, 42, 2, 10, '#8a9aa8').rect(58, 42, 5, 2, '#8a9aa8')
    c.ellipse(50, 52, 4, 2, '#ffffff').ellipse(44, 53, 3, 2, '#ffffff')
    // mirror and sink
    c.box(84, 12, 24, 24, '#dff3f8', '#7a4b2a').line(88, 24, 96, 16, '#ffffff').line(92, 28, 102, 18, '#ffffff')
    c.box(82, 46, 28, 8, '#ffffff', INK).rect(94, 40, 2, 6, '#8a9aa8').rect(92, 40, 4, 2, '#8a9aa8')
    shadow(c, 84, 24)
    c.box(84, 54, 24, 22, '#5c90a8', INK).rect(96, 55, 1, 20, INK).px(93, 64, '#f2d34b').px(99, 64, '#f2d34b')
    // toilet
    shadow(c, 124, 22)
    c.box(124, 36, 20, 16, '#ffffff', INK).rect(132, 34, 4, 2, '#8a9aa8').box(122, 52, 24, 8, '#f4f8fa', INK).box(126, 60, 16, 16, '#ffffff', INK).rect(127, 71, 14, 4, '#d3dde4')
    c.box(148, 48, 7, 7, '#ffffff', INK)
  },
  living(c) {
    wall(c, '#b9c9a0', '#8a6b4a')
    for (let x = 6; x < W; x += 16) c.rect(x, 0, 6, FLOOR - 4, '#c5d3ae')
    planks(c, '#c9925a', '#a8733f')
    rug(c, 34, 84, 92, 28, '#a34a5b', '#f2b84b')
    // bookshelf
    shadow(c, 8, 28)
    c.box(8, 16, 26, 60, '#7a4b2a', INK)
    const books = ['#d9583b', '#6fa8dc', '#f2b84b', '#5a9e5a', '#7d6bb5', '#f4f1ea']
    for (let shelf = 0; shelf < 4; shelf++) {
      const y = 19 + shelf * 14
      c.rect(10, y, 22, 12, '#4a2f20')
      for (let i = 0; i < 6; i++) if ((i + shelf) % 5) c.rect(11 + i * 3.4, y + 3 + ((i * 7 + shelf) % 3), 3, 9 - ((i * 7 + shelf) % 3), books[(i + shelf * 2) % 6])
    }
    picture(c, 48, 12, 22, 16, '#8fd0ee')
    picture(c, 76, 15, 14, 12, '#f2a9c0')
    // sofa
    shadow(c, 42, 62)
    c.box(44, 42, 58, 20, '#4f7d9c', INK).box(40, 50, 9, 26, '#5f93b5', INK).box(97, 50, 9, 26, '#5f93b5', INK)
    c.box(48, 58, 50, 16, '#6aa3c7', INK).rect(73, 59, 1, 10, INK).box(52, 50, 11, 10, '#f2b84b', INK)
    // television
    shadow(c, 112, 42)
    c.box(112, 60, 42, 16, '#8a5a36', INK).rect(133, 61, 1, 14, INK).box(114, 34, 38, 24, '#2b2433', INK).rect(116, 36, 34, 20, '#4a5a8a').line(119, 44, 126, 37, '#8fa0d0').rect(130, 58, 6, 2, INK)
  },
  hallway(c) {
    wall(c, '#e8c9a4', '#a8733f')
    c.rect(0, 34, W, 1, '#c99c6c').rect(0, 35, W, FLOOR - 39, '#dcb88e')
    planks(c, '#b5844e', '#946636')
    rug(c, 8, 88, 144, 20, '#5a7a9e', '#e9d8b8')
    // front door
    c.box(62, 10, 34, 57, '#5a9e5a', INK).box(66, 14, 12, 20, '#6fb36a', '#3d7345').box(80, 14, 12, 20, '#6fb36a', '#3d7345').box(66, 38, 12, 24, '#6fb36a', '#3d7345').box(80, 38, 12, 24, '#6fb36a', '#3d7345').ellipse(90, 36, 1.5, 1.5, '#f2d34b')
    rug(c, 62, 70, 34, 8, '#8a6b4a', '#6b4e33')
    // coats
    c.rect(10, 18, 40, 4, '#7a4b2a')
    for (const [x, color, len] of [[13, '#d9583b', 26], [24, '#f2b84b', 20], [36, '#4a6aa5', 28]]) c.box(x, 21, 10, len, color, INK).rect(x + 4, 22, 1, len - 2, '#2b243355')
    // shoe rack
    shadow(c, 104, 34)
    c.box(104, 58, 34, 18, '#8a5a36', INK).rect(105, 66, 32, 1, INK)
    for (const [x, y, color] of [[107, 62, '#d9583b'], [114, 62, '#d9583b'], [124, 62, '#f4f1ea'], [131, 62, '#f4f1ea'], [109, 70, '#4b5468'], [116, 70, '#4b5468'], [127, 70, '#5a9e5a']]) c.rect(x, y, 5, 3, color)
    c.box(112, 16, 18, 30, '#dff3f8', '#7a4b2a').line(115, 30, 124, 20, '#ffffff')
    plant(c, 143, 54)
  },
  bedroom(c) {
    wall(c, '#c3b5dd', '#8b7ab5')
    for (let y = 6; y < FLOOR - 8; y += 12) for (let x = 6 + (y % 24 ? 0 : 8); x < W; x += 16) c.px(x, y, '#f4f1ea').px(x + 1, y + 1, '#dcd2ee')
    planks(c, '#d0a06c', '#b07f4b')
    rug(c, 60, 88, 60, 24, '#e6b9c8', '#ffffff')
    windowPane(c, 72, 10, 34, 28)
    c.rect(68, 8, 42, 2, '#7a4b2a').rect(68, 10, 7, 32, '#f2b84b').rect(103, 10, 7, 32, '#f2b84b')
    // bed
    shadow(c, 8, 52, 80)
    c.box(8, 34, 50, 24, '#8a5a36', INK).box(10, 46, 46, 36, '#f4f1ea', INK).box(14, 46, 17, 10, '#ffffff', '#b9b0c4').box(35, 46, 17, 10, '#ffffff', '#b9b0c4').rect(11, 60, 44, 21, '#6fa8dc').rect(11, 60, 44, 3, '#9cc7ec')
    // nightstand
    shadow(c, 64, 18)
    c.box(64, 56, 18, 20, '#a8733f', INK).rect(65, 65, 16, 1, INK).rect(72, 60, 2, 2, '#f2d34b').rect(72, 48, 2, 8, '#7a4b2a').box(67, 40, 12, 9, '#ffe9a8', INK)
    // wardrobe
    shadow(c, 116, 36)
    c.box(116, 12, 36, 64, '#a8733f', INK).rect(134, 13, 1, 62, INK).rect(131, 42, 1, 6, '#f2d34b').rect(137, 42, 1, 6, '#f2d34b').box(119, 16, 12, 22, '#b98450', '#8a5a36').box(138, 16, 11, 22, '#b98450', '#8a5a36')
  },
  balcony(c) {
    c.rect(0, 0, W, FLOOR, '#9bd6f0').rect(0, 28, W, 38, '#b8e4f2')
    c.ellipse(136, 14, 8, 8, '#ffe28a')
    for (const [x, y] of [[26, 12], [84, 20]]) c.ellipse(x, y, 11, 4, '#ffffff').ellipse(x + 6, y - 3, 6, 4, '#ffffff')
    // skyline
    for (const [x, w, h, color] of [[0, 22, 26, '#c08b8b'], [20, 16, 34, '#a87a8a'], [38, 24, 20, '#cfa08a'], [64, 14, 38, '#a87a8a'], [80, 26, 24, '#c08b8b'], [108, 18, 32, '#b58496'], [126, 34, 18, '#cfa08a']]) {
      c.rect(x, FLOOR - h, w, h, color)
      for (let yy = FLOOR - h + 4; yy < FLOOR - 4; yy += 6) for (let xx = x + 3; xx < x + w - 3; xx += 5) c.rect(xx, yy, 2, 3, '#ffe9a8')
    }
    planks(c, '#b98f66', '#94704b')
    // railing and string lights
    c.rect(0, 40, W, 3, '#4b5468').rect(0, 70, W, 3, '#4b5468')
    for (let x = 4; x < W; x += 8) c.rect(x, 43, 2, 27, '#4b5468')
    for (let x = 0; x < W; x++) c.px(x, 6 + Math.sin((x / W) * Math.PI * 3) ** 2 * 5, '#4a4152')
    for (let x = 8; x < W; x += 16) c.rect(x, 7 + Math.sin((x / W) * Math.PI * 3) ** 2 * 5, 3, 3, (x / 8) % 4 === 1 ? '#f2d34b' : '#f08a6a')
    plant(c, 6, 56)
    plant(c, 22, 58, '#6fa8dc')
    plant(c, 140, 56, '#f2b84b')
    // table and chair
    shadow(c, 92, 36, 80)
    c.ellipse(112, 60, 16, 4, INK).ellipse(112, 59, 15, 3, '#f4f1ea').rect(111, 63, 3, 18, INK).rect(105, 80, 15, 2, INK).box(108, 50, 6, 7, '#d9583b', INK)
    c.box(82, 48, 12, 18, '#5a9e5a', INK).box(82, 64, 14, 5, '#6fb36a', INK).rect(83, 69, 2, 12, INK).rect(93, 69, 2, 12, INK)
  },
  generic(c) {
    wall(c, '#d9d2c4', '#a39a88')
    planks(c, '#bfa27c', '#9d825d')
    rug(c, 48, 88, 64, 22, '#7fa88a', '#f4f1ea')
    windowPane(c, 20, 10, 36, 28)
    picture(c, 72, 14, 18, 14, '#f2d9a0')
    plant(c, 6, 55)
    // table with chair
    shadow(c, 62, 46)
    c.box(62, 50, 46, 6, '#a8733f', INK).rect(65, 56, 3, 21, INK).rect(102, 56, 3, 21, INK).box(76, 60, 16, 17, '#c98a4b', INK).box(70, 42, 8, 8, '#f4f1ea', INK).box(88, 44, 12, 6, '#6fa8dc', INK)
    // shelf
    shadow(c, 120, 30)
    c.box(120, 18, 30, 58, '#8a5a36', INK)
    for (const y of [21, 39, 57]) c.rect(122, y, 26, 16, '#5e3b28')
    c.box(124, 28, 10, 9, '#f2b84b', INK).box(137, 30, 8, 7, '#d9583b', INK).box(126, 46, 18, 9, '#e9d8b8', INK).rect(124, 63, 3, 10, '#5a9e5a').rect(128, 62, 3, 11, '#d56a9b').rect(132, 64, 3, 9, '#6fa8dc').box(138, 64, 8, 9, '#8a9aa8', INK)
  },
}

function outside(c) {
  c.rect(0, 0, W, 72, '#9bd6f0').rect(0, 40, W, 32, '#c4e9f2')
  for (const [x, y] of [[30, 14], [112, 9]]) c.ellipse(x, y, 12, 4, '#ffffff').ellipse(x + 5, y - 4, 7, 4, '#ffffff')
  for (const [x, rx, ry] of [[12, 34, 20], [70, 44, 14], [140, 40, 22]]) c.ellipse(x, 70, rx, ry, '#7dbb74')
  // tree
  c.rect(17, 42, 5, 28, '#7a4b2a').ellipse(19, 32, 14, 14, '#3f7d4a').ellipse(15, 27, 6, 5, '#6fb36a')
  // pavement, kerb and road
  c.rect(0, 68, W, 34, '#cfc8c0').rect(0, 68, W, 2, '#5a9e5a')
  for (let x = 0; x < W; x += 20) c.rect(x, 70, 1, 32, '#b5ada4')
  c.rect(0, 85, W, 1, '#b5ada4').rect(0, 102, W, 3, '#f4f1ea').rect(0, 105, W, 15, '#5b5866')
  for (let x = 6; x < W; x += 28) c.rect(x, 112, 14, 2, '#f2d34b')
  // shelter with bench
  shadow(c, 46, 72, 78)
  c.rect(48, 30, 3, 50, '#4b5468').rect(113, 30, 3, 50, '#4b5468').rect(51, 36, 62, 34, '#dff3f8aa').line(58, 60, 78, 40, '#ffffff').line(64, 62, 84, 42, '#ffffff')
  c.box(42, 25, 80, 7, '#d9583b', INK).rect(43, 26, 78, 1, '#f08a6a')
  c.box(58, 64, 48, 4, '#b5763a', INK).rect(62, 68, 2, 10, INK).rect(100, 68, 2, 10, INK)
  // bus stop sign
  c.rect(136, 36, 2, 46, '#4b5468').ellipse(137, 28, 9, 9, INK).ellipse(137, 28, 8, 8, '#f2d34b')
  c.rect(133, 24, 2, 9, '#2f7d4a').rect(139, 24, 2, 9, '#2f7d4a').rect(135, 28, 4, 1, '#2f7d4a').box(131, 46, 12, 12, '#ffffff', INK).rect(133, 49, 8, 1, '#8a9aa8').rect(133, 52, 8, 1, '#8a9aa8')
}

/* ---- dirt ---- */

const ITEMS = {
  sock: (c, x, y, color = '#f4f1ea') => c.box(x, y, 5, 4, color, INK).box(x + 3, y + 2, 6, 4, color, INK),
  paper: (c, x, y) => c.box(x, y, 6, 5, '#ffffff', '#8a9aa8').px(x + 2, y + 2, '#8a9aa8').px(x + 3, y + 3, '#8a9aa8'),
  mug: (c, x, y, color = '#6fa8dc') => c.box(x, y, 6, 6, color, INK).px(x + 6, y + 2, INK).px(x + 6, y + 3, INK),
  plate: (c, x, y) => c.ellipse(x + 5, y + 2, 5, 2.5, INK).ellipse(x + 5, y + 2, 4, 1.5, '#ffffff').px(x + 4, y + 2, '#b5634a'),
  can: (c, x, y) => c.box(x, y, 7, 4, '#d9583b', INK).px(x + 5, y + 1, '#ffffff'),
  bag: (c, x, y) => c.ellipse(x + 8, y + 9, 8, 7, INK).ellipse(x + 8, y + 9, 7, 6, '#4b5468').rect(x + 6, y, 4, 3, INK).line(x + 4, y + 7, x + 7, y + 5, '#7a869c'),
  pizza: (c, x, y) => c.box(x, y, 16, 9, '#c9a06a', INK).rect(x + 2, y + 2, 12, 5, '#e0bd86').ellipse(x + 8, y + 4, 2, 1.5, '#d9583b'),
  puddle: (c, x, y, color = '#5c90a888') => c.ellipse(x + 9, y + 3, 9, 3, color).px(x + 4, y + 2, '#ffffff'),
  leaf: (c, x, y, color = '#c98a2b') => c.rect(x, y, 3, 2, color).px(x + 3, y + 2, '#7a4b2a'),
  hair: (c, x, y) => c.ellipse(x + 3, y + 2, 4, 2, '#6b606a').px(x, y, '#6b606a').px(x + 7, y + 3, '#6b606a'),
}

/** What lies around per room: items for the dusty stage and additional ones for the neglected stage. */
const MESS = {
  kitchen: [[['plate', 70, 43], ['mug', 110, 40], ['paper', 20, 104]], [['plate', 70, 40], ['plate', 71, 37], ['plate', 86, 43], ['bag', 138, 88], ['puddle', 52, 100, '#b5763a88'], ['can', 96, 110], ['pizza', 10, 88]]],
  bathroom: [[['sock', 76, 100], ['hair', 116, 92], ['puddle', 20, 82]], [['puddle', 90, 86], ['sock', 24, 106, '#d9583b'], ['paper', 140, 84], ['paper', 148, 92], ['hair', 60, 94], ['hair', 102, 110], ['bag', 4, 90]]],
  living: [[['mug', 120, 54], ['sock', 18, 98], ['paper', 134, 100]], [['pizza', 62, 88], ['can', 88, 106], ['can', 98, 102], ['bag', 138, 84], ['sock', 40, 110, '#6fa8dc'], ['plate', 140, 57], ['paper', 10, 84]]],
  hallway: [[['leaf', 72, 82], ['leaf', 100, 94], ['sock', 18, 100]], [['bag', 4, 80], ['bag', 18, 84], ['puddle', 66, 80, '#8a6b4a88'], ['leaf', 50, 108], ['leaf', 124, 84], ['paper', 110, 104], ['can', 138, 108], ['paper', 144, 84]]],
  bedroom: [[['sock', 66, 98], ['mug', 74, 51], ['paper', 124, 96]], [['sock', 100, 92, '#d9583b'], ['sock', 140, 84, '#5a9e5a'], ['sock', 20, 100, '#f2b84b'], ['plate', 60, 110], ['can', 94, 110], ['pizza', 136, 102], ['bag', 4, 88]]],
  balcony: [[['leaf', 30, 92], ['leaf', 66, 102], ['leaf', 120, 96, '#d9583b'], ['leaf', 146, 108]], [['leaf', 14, 106, '#d9583b'], ['leaf', 50, 86], ['leaf', 88, 110], ['bag', 50, 78], ['can', 100, 98], ['can', 110, 104], ['puddle', 128, 84], ['leaf', 104, 88, '#d9583b']]],
  generic: [[['paper', 58, 100], ['mug', 84, 44], ['sock', 124, 98]], [['bag', 140, 82], ['paper', 18, 88], ['paper', 24, 94], ['can', 96, 108], ['pizza', 28, 104], ['sock', 112, 88, '#6fa8dc'], ['plate', 60, 47]]],
}

function dust(c, seed, patches, alpha) {
  const rnd = random(seed)
  for (let i = 0; i < patches; i++) {
    const [x, y, rx] = [rnd() * W, FLOOR + 8 + rnd() * (H - FLOOR - 12), 6 + rnd() * 12]
    c.ellipse(x, y, rx, rx / 3, `#6b6068${alpha}`)
    for (let k = 0; k < 6; k++) c.px(x + (rnd() - 0.5) * rx * 3, y + (rnd() - 0.5) * rx, `#4a4152${alpha}`)
  }
  for (let i = 0; i < patches * 4; i++) c.px(rnd() * W, rnd() * FLOOR, `#4a4152${alpha}`)
}

function cobweb(c, x, y, dir) {
  const color = '#ffffffcc'
  for (const [dx, dy] of [[20, 0], [17, 9], [9, 17], [0, 20]]) c.line(x, y, x + dx * dir, y + dy, color)
  for (const r of [0.4, 0.7, 1]) {
    const points = [[20, 0], [17, 9], [9, 17], [0, 20]].map(([dx, dy]) => [x + dx * r * dir, y + dy * r])
    for (let i = 0; i < 3; i++) c.line(...points[i], ...points[i + 1], color)
  }
}

function dirt(template, stage) {
  const c = new Canvas(W, H)
  const seed = [...template].reduce((n, ch) => n * 31 + ch.charCodeAt(0), stage)
  c.rect(0, 0, W, H, stage === 2 ? '#5a4a3a1c' : '#4a3a2a3a')
  dust(c, seed, stage === 2 ? 5 : 13, stage === 2 ? '50' : '78')
  const [few, many] = MESS[template]
  for (const [item, ...args] of stage === 2 ? few : [...few, ...many]) ITEMS[item](c, ...args)
  if (stage === 3) {
    cobweb(c, 0, 0, 1)
    cobweb(c, W - 1, 0, -1)
  }
  return c
}

/* ---- particles ---- */

function particles() {
  const sheet = new Canvas(28, 21)
  // sparkle: grows and shrinks
  const star = (x, r) => {
    for (let i = -r; i <= r; i++) sheet.px(x + 3 + i, 3, '#fff6c8').px(x + 3, 3 + i, '#fff6c8')
    sheet.px(x + 3, 3, '#ffffff')
  }
  ;[0, 1, 3, 1].forEach((r, i) => star(i * 7, r))
  // dust mote
  ;[1, 1].forEach((_, i) => sheet.rect(i * 7 + 2, 9 + i, 2, 2, '#e9dcc4cc'))
  // fly: wings up and down
  ;[0, 1].forEach((i) => sheet.rect(i * 7 + 2, 17, 3, 2, '#2b2433').px(i * 7 + 1, 16 + i, '#dff3f8').px(i * 7 + 5, 16 + i, '#dff3f8'))
  const sprite = (row, count, fps) => ({
    sheet: 'particles', size: [7, 7], animations: { default: { fps, frames: Array.from({ length: count }, (_, i) => [i * 7, row * 7]) } },
  })
  return { sheet, sprites: { 'particle.sparkle': sprite(0, 4, 5), 'particle.dust': sprite(1, 2, 1), 'particle.fly': sprite(2, 2, 12) } }
}

/** Returns all sheets and sprites for scenes. */
export function rooms() {
  const still = (sheet, x) => ({ sheet, size: [W, H], animations: { default: { fps: 0, frames: [[x, 0]] } } })
  const sheets = {}
  const sprites = {}
  for (const [template, draw] of Object.entries(ROOMS)) {
    const name = `room-${template}`
    const base = new Canvas(W, H)
    draw(base)
    sheets[name] = new Canvas(W * 3, H)
    ;[base, dirt(template, 2), dirt(template, 3)].forEach((c, i) => sheets[name].blit(c, i * W, 0))
    sprites[`room.${template}.base`] = still(name, 0)
    sprites[`room.${template}.dirt.2`] = still(name, W)
    sprites[`room.${template}.dirt.3`] = still(name, W * 2)
  }
  sheets.outside = new Canvas(W, H)
  outside(sheets.outside)
  sprites['outside.busstop'] = still('outside', 0)
  const p = particles()
  sheets.particles = p.sheet
  return { sheets, sprites: { ...sprites, ...p.sprites } }
}
