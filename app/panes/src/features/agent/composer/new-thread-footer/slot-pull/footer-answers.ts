import type { SlotChoice } from '@/sdk/slot/slot-choice'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotFieldKind } from '@/sdk/slot/field/slot-field-kind'
import type { SlotOptionsSource } from '@/sdk/slot/field/slot-options-source'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotFooterState } from '@/sdk/slot/footer/slot-footer-state'

interface FieldView extends Omit<SlotField, 'kind' | 'showIf'> {
  kind: string
  showIf?: { field: string; value: string }
  toggle?: boolean
  options?: SlotChoice[]
  optionsAction?: string
}

export interface AnswerView {
  extension: string
  status: string
  footer?: { fields: FieldView[]; submit: string }
}

export type Contributor =
  | { extensionId: string; status: 'waiting' | 'silent' }
  | { extensionId: string; status: 'ready'; footer: SlotFooter }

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

function contributorOf(answer: AnswerView, expired: boolean): Contributor[] {
  const { extension: extensionId, status, footer } = answer
  if (status === 'ready' && footer) {
    const fields = footer.fields.flatMap(fieldOf)
    const shown = { extensionId, fields, submit: footer.submit }
    return [{ extensionId, status: 'ready', footer: shown }]
  }
  if (status === 'pending') return [{ extensionId, status: expired ? 'silent' : 'waiting' }]
  if (status === 'timed-out' || status === 'failed') return [{ extensionId, status: 'silent' }]
  return []
}

export function contributorsOf(answers: AnswerView[], expired: boolean): Contributor[] {
  return answers.flatMap((answer) => contributorOf(answer, expired))
}

export function moved(
  list: Contributor[],
  from: 'waiting' | 'silent',
  to: 'waiting' | 'silent',
): Contributor[] {
  return list.map((held) =>
    held.status === from ? { extensionId: held.extensionId, status: to } : held,
  )
}

export function footersOf(list: Contributor[]): SlotFooter[] {
  return list.flatMap((held) => (held.status === 'ready' ? [held.footer] : []))
}

export function stateOf(list: Contributor[], nameOf: (id: string) => string): SlotFooterState {
  const idsIn = (status: Contributor['status']) =>
    list.filter((held) => held.status === status).map((held) => held.extensionId)
  return {
    waiting: idsIn('waiting'),
    didNotAnswer: idsIn('silent').map((id) => ({ extensionId: id, name: nameOf(id) })),
  }
}
