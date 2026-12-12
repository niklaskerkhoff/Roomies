import { useMyMember, useSaveCharacter } from '@roomies/core'
import {
  ACCESSORIES, BOTTOMS, DEFAULT_CHARACTER, HAIR_COLORS, HAIR_STYLES, randomCharacter, SKINS, TOPS, type CharacterConfig,
} from '@roomies/scene'
import { useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'
import { CharacterSprite } from '../sprites/CharacterSprite'
import { Button, ErrorNote, Page, Panel } from '../ui'

const PREVIEWS = ['idle.down', 'walk.right', 'walk.up', 'clean'] as const

function Choice({ selected, label, onSelect, children }: { selected: boolean; label: string; onSelect: () => void; children: ReactNode }) {
  return <button type="button" className="choice" aria-pressed={selected} aria-label={label} onClick={onSelect}>{children}</button>
}

export function CharacterPage({ firstTime = false }: { firstTime?: boolean }) {
  const saved = useMyMember()?.character
  // Remount once the saved character is loaded, so that it becomes the initial state.
  return <CharacterEditor key={saved ? 'saved' : 'new'} initial={saved ?? DEFAULT_CHARACTER} firstTime={firstTime} />
}

function CharacterEditor({ initial, firstTime }: { initial: CharacterConfig; firstTime: boolean }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const save = useSaveCharacter()
  const [c, setC] = useState(initial)
  const set = (patch: Partial<CharacterConfig>) => setC((old) => ({ ...old, ...patch }))

  const variants = (label: string, count: number, selected: number | null, apply: (i: number) => Partial<CharacterConfig>) =>
    Array.from({ length: count }, (_, i) => (
      <Choice key={i} label={`${label} ${i + 1}`} selected={selected === i} onSelect={() => set(apply(i))}>
        <CharacterSprite config={{ ...c, ...apply(i) }} head={false} scale={2} animation="still" />
      </Choice>
    ))
  const colors = (label: string, list: string[], selected: string, apply: (color: string, i: number) => Partial<CharacterConfig>) =>
    list.map((color, i) => (
      <Choice key={color} label={`${label} ${i + 1}`} selected={selected === color} onSelect={() => set(apply(color, i))}>
        <span className="swatch" style={{ background: color }} />
      </Choice>
    ))

  return (
    <Page title={t(firstTime ? 'character.createTitle' : 'character.title')} back={firstTime ? undefined : true}>
      <div className="stage">
        {PREVIEWS.map((animation) => <CharacterSprite key={animation} config={c} animation={animation} scale={animation === 'idle.down' ? 6 : 3} />)}
      </div>
      <div className="button-row sticky-actions">
        <Button onClick={() => setC(randomCharacter(Math.random))}>{t('character.random')}</Button>
        <Button variant="primary" busy={save.isPending} onClick={() => save.mutate(c, { onSuccess: () => navigate(firstTime ? '/' : '/settings') })}>
          {t('common.save')}
        </Button>
      </div>
      <ErrorNote error={save.error} />
      <Panel title={t('character.skin')}><div className="choices">{colors(t('character.skin'), SKINS, SKINS[c.skin] ?? '', (_, skin) => ({ skin }))}</div></Panel>
      <Panel title={t('character.hair')}>
        <div className="choices">{variants(t('character.hair'), HAIR_STYLES.length, c.hair.style, (style) => ({ hair: { ...c.hair, style } }))}</div>
        <div className="choices">{colors(t('character.hairColor'), HAIR_COLORS, c.hair.color, (color) => ({ hair: { ...c.hair, color } }))}</div>
      </Panel>
      <Panel title={t('character.top')}><div className="choices">{variants(t('character.top'), TOPS.length, c.top, (top) => ({ top }))}</div></Panel>
      <Panel title={t('character.bottom')}><div className="choices">{variants(t('character.bottom'), BOTTOMS.length, c.bottom, (bottom) => ({ bottom }))}</div></Panel>
      <Panel title={t('character.accessory')}>
        <div className="choices">
          <Choice label={t('character.none')} selected={c.accessory === null} onSelect={() => set({ accessory: null })}>✕</Choice>
          {variants(t('character.accessory'), ACCESSORIES.length, c.accessory, (accessory) => ({ accessory }))}
        </div>
      </Panel>
    </Page>
  )
}
