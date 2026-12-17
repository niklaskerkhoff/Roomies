import {
  characterPose, frameAt, layoutScene, particlePose, TILE_HEIGHT, TILE_WIDTH, tileAt, WALL,
  type SceneCharacter, type SceneLayout, type SceneModel, type SceneRenderer, type SceneTile,
} from '@roomies/scene'
import 'pixi.js/unsafe-eval' // despite its name: replaces the parts that need eval, see the CSP
import { Application, Container, Graphics, Rectangle, Sprite, Text, Texture } from 'pixi.js'
import { loadSheet, spriteManifest } from '../sprites/assets'

const WALL_COLOR = 0x2b2433
const FONT = 'Jersey 10'
const FONT_SIZE = 13 // CSS pixels
const MAX_FPS = 20 // plenty for pixel art and kind to batteries

export interface PixiRendererOptions {
  /** Text in the speech bubble of absent members. */
  returnLabel(day: string | null): string
  onSelect?(tile: SceneTile): void
  /** Shows a still image, for people who prefer reduced motion. */
  still?: boolean
  onError?(error: unknown): void
}

type Animate = (time: number) => void

/**
 * Draws scenes with PixiJS. The canvas works in physical pixels: the art is scaled by an
 * integer and stays crisp, texts are drawn on top in their natural resolution.
 */
export class PixiRenderer implements SceneRenderer<HTMLElement> {
  private app: Application | undefined
  private target: HTMLElement | undefined
  private model: SceneModel | undefined
  private layout: SceneLayout | undefined
  private observer: ResizeObserver | undefined
  private animations: Animate[] = []
  private width = 0
  private destroyed = false
  private revision = 0
  private readonly textures = new Map<string, Texture>()

  constructor(private readonly options: PixiRendererOptions) {}

  mount(target: HTMLElement): void {
    this.target = target
    void this.start(target).catch((error: unknown) => {
      if (!this.destroyed) this.options.onError?.(error)
    })
  }

  private async start(target: HTMLElement): Promise<void> {
    const app = new Application()
    await app.init({ backgroundAlpha: 0, antialias: false, roundPixels: true, resolution: 1, preference: 'webgl', autoStart: false })
    if (this.destroyed) {
      app.destroy(true)
      return
    }
    this.app = app
    const { canvas } = app
    canvas.className = 'scene-canvas'
    canvas.style.touchAction = 'pan-y' // keep the page scrollable
    if (this.options.onSelect) canvas.addEventListener('click', this.select)
    target.append(canvas)
    this.observer = new ResizeObserver(() => {
      if (target.clientWidth !== this.width) this.rebuild()
    })
    this.observer.observe(target)
    app.ticker.maxFPS = MAX_FPS
    app.ticker.add(() => this.draw(performance.now()))
    if (!this.options.still) app.start()
    this.rebuild()
  }

  update(model: SceneModel): void {
    if (JSON.stringify(model) === JSON.stringify(this.model)) return
    this.model = model
    this.rebuild()
  }

  destroy(): void {
    this.destroyed = true
    this.observer?.disconnect()
    this.animations = []
    // Frees the canvas, the WebGL context and all textures.
    this.app?.destroy({ removeView: true, releaseGlobalResources: false }, { children: true, texture: true, textureSource: true })
    this.app = undefined
  }

  private readonly select = (event: MouseEvent) => {
    if (!this.layout || !this.model) return
    const factor = window.devicePixelRatio / this.layout.scale
    const tile = this.model.tiles[tileAt(this.layout, event.offsetX * factor, event.offsetY * factor)]
    if (tile) this.options.onSelect?.(tile)
  }

  private draw(time: number): void {
    for (const animate of this.animations) animate(time)
    this.app?.render()
  }

  private rebuild(): void {
    void this.build().catch((error: unknown) => {
      if (!this.destroyed) this.options.onError?.(error)
    })
  }

  private async build(): Promise<void> {
    const { app, target, model } = this
    if (!app || !target || !model) return
    const revision = ++this.revision
    await Promise.all([this.loadTextures(model), document.fonts?.load(`${FONT_SIZE}px "${FONT}"`)])
    // Something newer may have started while the images were loading.
    if (this.destroyed || revision !== this.revision) return

    const ratio = window.devicePixelRatio
    this.width = target.clientWidth
    const layout = layoutScene(model.tiles.length, this.width, ratio)
    this.layout = layout
    const size = [layout.width * layout.scale, layout.height * layout.scale] as const
    app.renderer.resize(...size)
    app.canvas.style.width = `${size[0] / ratio}px`
    app.canvas.style.height = `${size[1] / ratio}px`

    for (const child of app.stage.removeChildren()) child.destroy({ children: true })
    this.animations = []
    const art = new Container({ scale: layout.scale })
    const texts = new Container()
    app.stage.addChild(art, texts)
    model.tiles.forEach((tile, i) => this.addTile(tile, layout.tiles[i]!, art, texts, layout.scale, ratio))
    this.draw(this.options.still ? 0 : performance.now())
  }

  private addTile(tile: SceneTile, at: { x: number; y: number }, art: Container, texts: Container, scale: number, ratio: number): void {
    const root = new Container({ x: at.x, y: at.y })
    root.addChild(new Graphics().rect(-WALL, -WALL, TILE_WIDTH + 2 * WALL, TILE_HEIGHT + 2 * WALL).fill(WALL_COLOR))
    for (const key of tile.layers) root.addChild(new Sprite(this.texture(key)))

    const people = new Container({ sortableChildren: true })
    root.addChild(people)
    tile.characters.forEach((character, i) => {
      const labels = new Container()
      texts.addChild(labels)
      this.addCharacter(character, i, people, labels, (x, y) => [(at.x + x) * scale, (at.y + y) * scale], ratio)
    })

    const { particles } = tile
    for (let i = 0; particles && i < particles.count; i++) {
      const sprite = new Sprite({ texture: this.texture(particles.sprite), anchor: 0.5 })
      root.addChild(sprite)
      this.animations.push((time) => {
        const pose = particlePose(particles, tile, i, time)
        sprite.position.set(Math.round(pose.x), Math.round(pose.y))
        sprite.alpha = pose.alpha
        sprite.texture = this.texture(particles.sprite, 'default', pose.timeMs)
      })
    }
    art.addChild(root)
  }

  private addCharacter(
    character: SceneCharacter, index: number, people: Container, labels: Container,
    toPhysical: (x: number, y: number) => [number, number], ratio: number,
  ): void {
    const body = new Container()
    const layers = character.layers.map(({ sprite, tint }) => ({ key: sprite, sprite: body.addChild(new Sprite({ tint })) }))
    people.addChild(body)
    const height = layers[0] ? this.texture(layers[0].key).height : 0

    const label = (text: string, fill: number, background: number, alpha: number) => {
      const box = new Container()
      const content = new Text({ text, style: { fontFamily: FONT, fontSize: FONT_SIZE * ratio, fill } })
      const [w, h] = [Math.ceil(content.width + 8 * ratio), Math.ceil(content.height)]
      content.position.set(Math.round(4 * ratio), 0)
      box.addChild(new Graphics().rect(0, 0, w, h).fill({ color: background, alpha }), content)
      box.pivot.set(Math.round(w / 2), h)
      labels.addChild(box)
      return box
    }
    const name = label(character.name, 0xffffff, WALL_COLOR, 0.65)
    const bubble = character.returnsOn === undefined ? undefined : label(this.options.returnLabel(character.returnsOn), 0x3b2a3a, 0xfffdf5, 1)
    if (bubble) bubble.addChild(new Graphics().poly([bubble.pivot.x - 3 * ratio, bubble.pivot.y, bubble.pivot.x + 3 * ratio, bubble.pivot.y, bubble.pivot.x, bubble.pivot.y + 4 * ratio]).fill(0xfffdf5))

    this.animations.push((time) => {
      const pose = characterPose(character.action, time)
      const x = pose.x - 8
      const y = pose.y - height
      body.position.set(x, y)
      body.zIndex = pose.y
      for (const layer of layers) layer.sprite.texture = this.texture(layer.key, pose.animation, time)
      const [px, top] = toPhysical(pose.x, y)
      const gap = 2 * ratio
      if (bubble) {
        // Neighbours at the bus stop alternate in height, otherwise their bubbles overlap.
        bubble.position.set(Math.round(px), Math.round(top - gap * 2 - (index % 2) * bubble.height))
        name.position.set(Math.round(px), Math.round(toPhysical(pose.x, pose.y)[1] + name.height + (index % 2) * name.height))
      } else {
        name.position.set(Math.round(px), Math.round(top - gap))
      }
    })
  }

  private async loadTextures(model: SceneModel): Promise<void> {
    const manifest = spriteManifest()
    const keys = new Set(model.tiles.flatMap((t) => [
      ...t.layers, ...(t.particles ? [t.particles.sprite] : []), ...t.characters.flatMap((c) => c.layers.map((l) => l.sprite)),
    ]))
    const sheets = new Set([...keys].flatMap((key) => manifest.sprites[key]?.sheet ?? []))
    await Promise.all([...sheets].map(async (sheet) => {
      if (this.textures.has(sheet)) return
      const texture = Texture.from({ resource: await loadSheet(sheet), scaleMode: 'nearest' }, true)
      this.textures.set(sheet, texture)
    }))
  }

  /** The texture for a frame of a sprite; empty if an asset pack lacks it. */
  private texture(key: string, animation = 'default', time = 0): Texture {
    const frame = frameAt(spriteManifest(), key, animation, time)
    const sheet = frame && this.textures.get(frame.sheet)
    if (!sheet) return Texture.EMPTY
    const id = `${frame.sheet}/${frame.x}/${frame.y}/${frame.width}x${frame.height}`
    let texture = this.textures.get(id)
    if (!texture) {
      texture = new Texture({ source: sheet.source, frame: new Rectangle(frame.x, frame.y, frame.width, frame.height) })
      this.textures.set(id, texture)
    }
    return texture
  }
}
