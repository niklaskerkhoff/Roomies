import { characterLayers, DEFAULT_CHARACTER, frameAt, type CharacterConfig } from '@roomies/scene'
import { useEffect, useRef } from 'react'
import { loadSheet, spriteManifest, tintedFrame } from './assets'

const WIDTH = 16
const HEIGHT = 24

interface Props {
  config: CharacterConfig | null
  animation?: string
  scale?: number
  /** Shows the upper body only, for avatars in lists. */
  head?: boolean
  label?: string
}

/** Draws a character on a small 2D canvas. Scenes with several characters use PixiJS instead. */
export function CharacterSprite({ config, animation = 'idle.down', scale = 3, head = false, label }: Props) {
  const ref = useRef<HTMLCanvasElement>(null)
  const character = config ?? DEFAULT_CHARACTER
  const key = JSON.stringify(character)

  useEffect(() => {
    const ctx = ref.current?.getContext('2d')
    if (!ctx) return
    const layers = characterLayers(JSON.parse(key) as CharacterConfig)
    if (animation === 'clean') layers.push({ sprite: 'char.prop.broom', tint: '#ffffff' })
    const manifest = spriteManifest()
    let stopped = false
    let request = 0

    void Promise.all(
      layers.map(async (layer) => {
        const sheet = manifest.sprites[layer.sprite]?.sheet
        return { ...layer, image: sheet ? await loadSheet(sheet) : null }
      }),
    ).then((loaded) => {
      let last = ''
      const draw = (time: number) => {
        if (stopped) return
        const frames = loaded.map((l) => frameAt(manifest, l.sprite, animation, time))
        const signature = frames.map((f) => f?.x).join()
        if (signature !== last) {
          last = signature
          ctx.clearRect(0, 0, WIDTH, HEIGHT)
          loaded.forEach(({ image, tint }, i) => {
            const frame = frames[i]
            if (image && frame) ctx.drawImage(tintedFrame(image, frame, tint), 0, 0)
          })
        }
        if (!head && animation !== 'still') request = requestAnimationFrame(draw)
      }
      draw(0)
    }, () => undefined)

    return () => {
      stopped = true
      cancelAnimationFrame(request)
    }
  }, [key, animation, head])

  const height = head ? 14 : HEIGHT
  return (
    <canvas
      ref={ref}
      className="character"
      width={WIDTH}
      height={height}
      style={{ width: WIDTH * scale, height: height * scale }}
      role={label ? 'img' : undefined}
      aria-label={label}
      aria-hidden={label ? undefined : true}
    />
  )
}
