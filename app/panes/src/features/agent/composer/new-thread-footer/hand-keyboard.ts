import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import type { ChoiceEnd } from '@/features/agent/composer/new-thread-footer/choice-end'
import {
  resolvedValue,
  useFooterValues,
} from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import type { Placed } from '@/features/agent/composer/new-thread-footer/placed'

export const keyOf = ({ footer, field }: Placed) => `${footer.extensionId}/${field.id}`

export function nothingIn(value: FieldValue): boolean {
  return value === '' || (Array.isArray(value) && value.length === 0)
}

function openedBy({ footer, field }: Placed, value: FieldValue): Placed | undefined {
  const opened = footer.fields.find(
    ({ showIf }) => showIf?.[0] === field.id && showIf[1] === String(value),
  )
  return opened && { footer, field: opened }
}

function emptyList(draftId: string, { footer, field }: Placed): boolean {
  const { kind } = field.kind
  if (kind !== 'select' && kind !== 'multiselect') return false
  const held = useFooterValues.getState()[draftId]?.[footer.extensionId]?.[field.id]
  return nothingIn(resolvedValue(field, held))
}

function controlOf(root: Element | null, key: string): HTMLElement | null | undefined {
  const slots = Array.from(root?.querySelectorAll<HTMLElement>('[data-footer-field]') ?? [])
  const slot = slots.find((node) => node.dataset.footerField === key)
  return slot?.querySelector<HTMLElement>('input, button')
}

interface Choosing {
  draftId: string
  root: Element | null
  placed: Placed
  value: FieldValue
  end: ChoiceEnd
  onSettled: () => void
}

export function handKeyboard({ draftId, root, placed, value, end, onSettled }: Choosing): void {
  const opened = openedBy(placed, value)
  const control = opened && controlOf(root, keyOf(opened))
  if (!control) return onSettled()
  control.focus()
  const wanted = end === 'picked' && emptyList(draftId, opened)
  if (wanted && control.getAttribute('aria-expanded') === 'false') control.click()
}
