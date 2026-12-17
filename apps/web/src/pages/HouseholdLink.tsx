import { useMe, useSelectHousehold } from '@roomies/core'
import { useEffect } from 'react'
import { useNavigate, useParams } from 'react-router'

/** Target of notifications: /h/{household}/{path} selects the household and opens the path. */
export function HouseholdLink() {
  const { hid, '*': path } = useParams()
  const known = useMe().data?.households.some((h) => h.id === hid)
  const select = useSelectHousehold()
  const navigate = useNavigate()
  useEffect(() => {
    if (hid && known) select(hid)
    void navigate(known ? `/${path}` : '/', { replace: true })
  }, [hid, known, path, select, navigate])
  return null
}
