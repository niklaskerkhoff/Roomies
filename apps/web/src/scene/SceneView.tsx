import type { SceneModel, SceneRenderer, SceneTile } from '@roomies/scene'
import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { formatDay } from '../ui/format'

/** Draws a scene. Purely decorative for screen readers: pages list the same information as text. */
export function SceneView({ model, label, onSelect }: { model: SceneModel; label: string; onSelect?: (tile: SceneTile) => void }) {
  const { t } = useTranslation()
  const target = useRef<HTMLDivElement>(null)
  const latest = useRef({ model, onSelect })
  const renderer = useRef<SceneRenderer<HTMLElement>>(undefined)
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    latest.current = { model, onSelect }
    renderer.current?.update(model)
  }, [model, onSelect])

  const selectable = !!onSelect
  useEffect(() => {
    let stopped = false
    // PixiJS is large, so it is only loaded where a scene is shown.
    import('./PixiRenderer').then(({ PixiRenderer }) => {
      if (stopped || !target.current) return
      const created = new PixiRenderer({
        returnLabel: (day) => (day ? t('scene.returns', { date: formatDay(day) }) : t('scene.returnsOpen')),
        onSelect: selectable ? (tile) => latest.current.onSelect?.(tile) : undefined,
        still: matchMedia('(prefers-reduced-motion: reduce)').matches,
        onError: () => setFailed(true),
      })
      renderer.current = created
      created.mount(target.current)
      created.update(latest.current.model)
    }, () => setFailed(true))
    return () => {
      stopped = true
      renderer.current?.destroy()
      renderer.current = undefined
    }
  }, [t, selectable])

  if (failed) return null
  return <div ref={target} className={`scene ${selectable ? 'scene-selectable' : ''}`} role="img" aria-label={label} />
}
