import { useCurrentHousehold, useMe, useMyMember } from '@roomies/core'
import { useTranslation } from 'react-i18next'
import { CharacterSprite } from '../sprites/CharacterSprite'
import { Page } from '../ui'

export function HomePage() {
  const { t } = useTranslation()
  const household = useCurrentHousehold()
  const me = useMyMember()
  return (
    <Page title={household?.name}>
      <div className="hero">
        <CharacterSprite config={me?.character ?? null} scale={5} />
        <p className="speech">{t('home.hello', { name: useMe().data?.user.displayName })}</p>
      </div>
    </Page>
  )
}
