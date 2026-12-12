// Generates app icons and placeholder sprites: make sprites
import fs from 'node:fs'
import path from 'node:path'
import { characters } from './characters.mjs'
import { icon } from './icons.mjs'
import { rooms } from './rooms.mjs'
import { ui } from './ui.mjs'

const root = path.resolve(import.meta.dirname, '../..')
const write = (file, canvas) => {
  const target = path.join(root, file)
  fs.mkdirSync(path.dirname(target), { recursive: true })
  fs.writeFileSync(target, canvas.png())
  console.log('wrote', file)
}

write('apps/web/public/icons/icon-192.png', icon(192, { padding: 0.08 }))
write('apps/web/public/icons/icon-512.png', icon(512, { padding: 0.08 }))
write('apps/web/public/icons/icon-maskable-512.png', icon(512, { padding: 0.2 }))
write('apps/web/public/icons/apple-touch-icon.png', icon(180, { padding: 0.08 }))

const manifest = { version: 1, sheets: {}, sprites: {} }
const addSheet = (name, canvas) => {
  manifest.sheets[name] = `placeholder/${name}.png`
  write(`assets/placeholder/${name}.png`, canvas)
}

const chars = characters()
addSheet('characters', chars.sheet)
Object.assign(manifest.sprites, chars.sprites)

const scenes = rooms()
for (const [name, canvas] of Object.entries(scenes.sheets)) addSheet(name, canvas)
Object.assign(manifest.sprites, scenes.sprites)

for (const [key, canvas] of Object.entries(ui)) {
  const name = key.replaceAll('.', '-')
  addSheet(name, canvas)
  manifest.sprites[key] = {
    sheet: name,
    size: [canvas.width, canvas.height],
    slice: 4,
    animations: { default: { fps: 0, frames: [[0, 0]] } },
  }
}

// One sprite per line keeps the file reviewable.
const lines = (entries) => Object.entries(entries).map(([k, v]) => `    ${JSON.stringify(k)}: ${JSON.stringify(v)}`).join(',\n')
fs.writeFileSync(
  path.join(root, 'assets/manifest.json'),
  `{\n  "version": ${manifest.version},\n  "sheets": {\n${lines(manifest.sheets)}\n  },\n  "sprites": {\n${lines(manifest.sprites)}\n  }\n}\n`,
)
