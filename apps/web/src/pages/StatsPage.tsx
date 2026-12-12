import { useCompletions, useHousehold, useStats, useUndoCompletion, type Completion } from '@roomies/core'
import { useTranslation } from 'react-i18next'
import { AmountBars, BalanceBars } from '../charts/Bars'
import { Button, Empty, ErrorNote, Page, Panel, QueryView } from '../ui'
import { formatDateTime } from '../ui/format'

function useMemberName() {
  const members = useHousehold().data?.members
  return (id: string) => members?.find((m) => m.id === id)?.displayName ?? '?'
}

function HistoryRow({ completion }: { completion: Completion }) {
  const { t } = useTranslation()
  const nameOf = useMemberName()
  const undo = useUndoCompletion()
  const { memberId, assigneeId } = completion
  return (
    <li>
      <div className="row">
        <div className="grow">
          <strong>{completion.taskTitle}</strong>
          <small>
            {nameOf(memberId)}
            {assigneeId && assigneeId !== memberId && ` (${t('stats.insteadOf', { name: nameOf(assigneeId) })})`}
            {` · ${formatDateTime(completion.completedAt)}`}
          </small>
        </div>
        {completion.canUndo && <Button variant="quiet" busy={undo.isPending} onClick={() => undo.mutate(completion.id)}>{t('tasks.undo')}</Button>}
      </div>
      <ErrorNote error={undo.error} />
    </li>
  )
}

function History() {
  const { t } = useTranslation()
  const history = useCompletions()
  return (
    <Panel title={t('stats.history')}>
      <QueryView query={history}>
        {({ pages }) => {
          const items = pages.flatMap((p) => p.items)
          return items.length > 0 ? <ul className="list">{items.map((c) => <HistoryRow key={c.id} completion={c} />)}</ul> : <Empty>{t('stats.empty')}</Empty>
        }}
      </QueryView>
      {history.hasNextPage && <Button busy={history.isFetchingNextPage} onClick={() => void history.fetchNextPage()}>{t('stats.more')}</Button>}
    </Panel>
  )
}

export function StatsPage() {
  const { t } = useTranslation()
  const stats = useStats()
  const nameOf = useMemberName()
  return (
    <Page title={t('stats.title')} back="/more">
      <QueryView query={stats}>
        {({ members, tasks }) => (
          <>
            <Panel title={t('stats.completions')}>
              <AmountBars rows={members.map((m) => ({
                id: m.memberId, label: nameOf(m.memberId), value: m.completions, text: `${m.completions} (${Math.round(m.share * 100)} %)`,
              }))} />
            </Panel>
            {tasks.length > 0 && (
              <Panel title={t('stats.balance')}>
                <small>{t('stats.balanceHint')}</small>
                {tasks.map((task) => (
                  <section key={task.taskId} className="chart-group">
                    <h3>{task.title}</h3>
                    <BalanceBars rows={task.members.map((m) => ({ id: m.memberId, label: `${nameOf(m.memberId)} (${m.completions}×)`, value: m.balance }))} />
                  </section>
                ))}
              </Panel>
            )}
          </>
        )}
      </QueryView>
      <History />
    </Page>
  )
}
