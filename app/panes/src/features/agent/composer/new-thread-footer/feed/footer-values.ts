import { create } from 'zustand'
<<<<<<< HEAD:app/panes/src/features/agent/composer/new-thread-footer/footer-values.ts
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { FieldValue } from './field-value'
import { useFooterFeed } from './footer-feed'
=======
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/new-thread-footer/feed/footer-values.ts

type Held = Record<string, Record<string, FieldValue>>

interface FooterEntry {
  ext: string
  submit: string
  values: Record<string, FieldValue>
}

export const useFooterValues = create<Record<string, Held | undefined>>()(() => ({}))

export function setFooterValue(
  draftId: string,
  extensionId: string,
  fieldId: string,
  value: FieldValue,
): void {
  useFooterValues.setState((all) => {
    const held = all[draftId] ?? {}
    const fields = { ...held[extensionId], [fieldId]: value }
    return { [draftId]: { ...held, [extensionId]: fields } }
  })
}

export function forgetFooterValues(draftId: string): void {
  useFooterValues.setState({ [draftId]: undefined })
}

export function resolvedValue(field: SlotField, chosen: FieldValue | undefined): FieldValue {
  if (chosen !== undefined) return chosen
  if (field.kind.kind === 'toggle') {
    return field.default === undefined ? field.kind.value : field.default === 'true'
  }
  if (field.kind.kind === 'multiselect') return field.default ? [field.default] : []
  return field.default ?? ''
}

export function visibleFields(
  fields: SlotField[],
  chosen: Record<string, FieldValue> | undefined,
): SlotField[] {
  const shown = (field: SlotField): boolean => {
    if (!field.showIf) return true
    const [otherId, expected] = field.showIf
    const other = fields.find((candidate) => candidate.id === otherId)
    if (!other) return false
    return String(resolvedValue(other, chosen?.[otherId])) === expected
  }
  return fields.filter(shown)
}

function valuesOf(
  footer: SlotFooter,
  chosen: Record<string, FieldValue> | undefined,
): Record<string, FieldValue> {
  const shown = visibleFields(footer.fields, chosen)
  return Object.fromEntries(
    shown.map((field) => [field.id, resolvedValue(field, chosen?.[field.id])]),
  )
}

export function footerEntries(draftId: string): FooterEntry[] {
  const held = useFooterValues.getState()[draftId]
  const { footers } = useFooterFeed.getState()
  return footers.map((footer) => ({
    ext: footer.extensionId,
    submit: footer.submit,
    values: valuesOf(footer, held?.[footer.extensionId]),
  }))
}
