import { expect, it } from 'vitest'
import { createI18n, notificationText } from './index'

it.each([
  ['task_due', { task: 'Bad putzen' }, 'Du bist dran: Bad putzen', 'Heute fällig.'],
  ['task_overdue', { task: 'Bad putzen', count: '1' }, 'Überfällig: Bad putzen', 'Seit gestern.'],
  ['task_overdue', { task: 'Bad putzen', count: '3' }, 'Überfällig: Bad putzen', 'Seit 3 Tagen.'],
  ['task_taken_over', { task: 'Bad putzen', member: 'Ben' }, 'Ben war für dich fleißig', '„Bad putzen“ ist erledigt.'],
  ['voucher_redeemed', { voucher: 'Kochen', member: 'Ben' }, 'Ben wünscht sich einen Gefallen', '„Kochen“ – wer übernimmt das?'],
  ['voucher_fulfilled', { voucher: 'Kochen', member: 'Ben' }, 'Dein Gutschein wurde erfüllt', 'Ben hat „Kochen“ erledigt.'],
  ['from_the_future', {}, 'Roomies', 'Es gibt etwas Neues in deiner WG.'],
])('translates %s', (type, params, title, body) => {
  expect(notificationText(createI18n(), { type, params: params as Record<string, string>, url: '/', tag: '' })).toEqual({ title, body })
})
