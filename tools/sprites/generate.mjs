// Generates app icons and placeholder sprites: make sprites
import fs from 'node:fs'
import path from 'node:path'
import { icon } from './icons.mjs'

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
