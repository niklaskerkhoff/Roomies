import fs from 'node:fs'
import path from 'node:path'
import type { Plugin } from 'vite'

const PREFIX = '/pixel/'
const TYPES: Record<string, string> = { '.json': 'application/json', '.png': 'image/png' }

/**
 * Serves the sprite assets below /pixel/ in development and copies the built-in ones
 * into the build. An external asset folder wins over the built-in one, as in production.
 */
export function sprites({ builtin, external }: { builtin: string; external?: string }): Plugin {
  let root = ''
  let outDir = ''
  return {
    name: 'roomies-sprites',
    configResolved(config) {
      root = path.resolve(config.root, builtin)
      outDir = path.resolve(config.root, config.build.outDir)
    },
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        const url = new URL(req.url ?? '/', 'http://localhost').pathname
        if (!url.startsWith(PREFIX)) return next()
        for (const dir of [external && path.resolve(external), root]) {
          if (!dir) continue
          const file = path.join(dir, url.slice(PREFIX.length))
          if (file.startsWith(dir + path.sep) && fs.statSync(file, { throwIfNoEntry: false })?.isFile()) {
            res.setHeader('Content-Type', TYPES[path.extname(file)] ?? 'application/octet-stream')
            res.setHeader('Cache-Control', 'no-cache')
            fs.createReadStream(file).pipe(res)
            return
          }
        }
        res.statusCode = 404
        res.end()
      })
    },
    writeBundle() {
      fs.cpSync(root, path.join(outDir, PREFIX), { recursive: true })
    },
  }
}
