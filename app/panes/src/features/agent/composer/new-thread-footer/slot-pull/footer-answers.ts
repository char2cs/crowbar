import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotFieldKind } from '@/sdk/slot/field/slot-field-kind'
import type { SlotOptionsSource } from '@/sdk/slot/field/slot-options-source'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotFooterState } from '@/sdk/slot/footer/slot-footer-state'
import type { AnswerView } from './answer-view'
import type { Contributor } from './contributor'

type FieldView = NonNullable<AnswerView['footer']>['fields'][number]

const READY = 'ready'
const WAITING = 'waiting'
const SILENT = 'silent'

type Unanswered = typeof WAITING | typeof SILENT

function optionsOf({ options, optionsAction }: FieldView): SlotOptionsSource {
  if (optionsAction) return { kind: 'fromAction', value: optionsAction }
  return { kind: 'fixed', value: options ?? [] }
}

function kindOf(view: FieldView): SlotFieldKind | null {
  if (view.kind === 'text') return { kind: 'text' }
  if (view.kind === 'toggle') return { kind: 'toggle', value: view.toggle ?? false }
  if (view.kind === 'select') return { kind: 'select', value: optionsOf(view) }
  if (view.kind === 'multiselect') return { kind: 'multiselect', value: optionsOf(view) }
  return null
}

function fieldOf(view: FieldView): SlotField[] {
  const kind = kindOf(view)
  if (!kind) return []
  const { id, label, required, placeholder, pattern, showIf } = view
  const rule: SlotField['showIf'] = showIf && [showIf.field, showIf.value]
  const field = { id, label, kind, required, default: view.default, placeholder, pattern }
  return [{ ...field, showIf: rule }]
}

function contributorOf({ extension: extensionId, status, footer }: AnswerView): Contributor[] {
  if (status === READY && footer) {
    const fields = footer.fields.flatMap(fieldOf)
    const shown = { extensionId, fields, submit: footer.submit }
    return [{ extensionId, status: READY, footer: shown }]
  }
  if (status === 'pending') return [{ extensionId, status: WAITING }]
  if (status === 'timed-out' || status === 'failed') return [{ extensionId, status: SILENT }]
  return []
}

export function contributorsOf(answers: AnswerView[]): Contributor[] {
  return answers.flatMap(contributorOf)
}

export function lapsed(list: Contributor[]): Contributor[] {
  return moved(list, WAITING, SILENT)
}

export function asking(list: Contributor[]): Contributor[] {
  return moved(list, SILENT, WAITING)
}

function moved(list: Contributor[], from: Unanswered, to: Unanswered): Contributor[] {
  return list.map((held) =>
    held.status === from ? { extensionId: held.extensionId, status: to } : held,
  )
}

export function footersOf(list: Contributor[]): SlotFooter[] {
  return list.flatMap((held) => (held.status === READY ? [held.footer] : []))
}

export function stateOf(list: Contributor[], nameOf: (id: string) => string): SlotFooterState {
  const state: SlotFooterState = { waiting: [], didNotAnswer: [] }
  for (const { extensionId, status } of list) {
    if (status === WAITING) state.waiting.push(extensionId)
    if (status === SILENT) state.didNotAnswer.push({ extensionId, name: nameOf(extensionId) })
  }
  return state
}
