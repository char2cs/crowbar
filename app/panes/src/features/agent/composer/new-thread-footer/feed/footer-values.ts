import { create } from 'zustand'
import { createLocalRecord } from '@/lib/persistence/local-record'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'

type Held = Record<string, Record<string, FieldValue>>

interface FooterEntry {
  ext: string
  submit: string
  values: Record<string, FieldValue>
}

const values = createLocalRecord<Held>('crowbar:draft-footer:v1')

export const heldFooterValues = values.read
export const useHeldFooterValues = values.useValue

const useAutoOpened = create<Record<string, true | undefined>>()(() => ({}))

export function useHasAutoOpened(draftId: string): boolean {
  return useAutoOpened((opened) => opened[draftId] === true)
}

export function claimAutoOpen(draftId: string): boolean {
  if (useAutoOpened.getState()[draftId]) return false
  useAutoOpened.setState({ [draftId]: true })
  return true
}

export function releaseAutoOpen(draftId: string): void {
  useAutoOpened.setState({ [draftId]: undefined })
}

export function setFooterValue(
  draftId: string,
  extensionId: string,
  fieldId: string,
  value: FieldValue,
): void {
  const held = values.read(draftId)
  const fields = { ...held?.[extensionId], [fieldId]: value }
  values.write(draftId, { ...held, [extensionId]: fields })
}

export function forgetFooterValues(draftId: string): void {
  values.forget(draftId)
  releaseAutoOpen(draftId)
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
  const held = values.read(draftId)
  const { footers } = useFooterFeed.getState()
  return footers.map((footer) => ({
    ext: footer.extensionId,
    submit: footer.submit,
    values: valuesOf(footer, held?.[footer.extensionId]),
  }))
}
