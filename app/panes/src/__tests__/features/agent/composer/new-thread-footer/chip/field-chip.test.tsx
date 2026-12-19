import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/composer/new-thread-footer/field-chip.test.tsx
import { FieldChip } from '@/features/agent/composer/new-thread-footer/chip/field-chip'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import type { SlotField } from '@/sdk/slot/field/slot-field'
=======
import { FieldChip } from '@/features/agent/composer/new-thread-footer/chip/field-chip'
import type { FieldValue } from '@/features/agent/composer/new-thread-footer/chip/field-value'
import type { SlotField } from '@/sdk/slot/field/slot-field'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/composer/new-thread-footer/chip/field-chip.test.tsx

const target = { spaceId: 's1', folderId: 'f1' }
const field = (over: Partial<SlotField> & Pick<SlotField, 'kind'>): SlotField => ({
  id: 'f',
  label: 'Name',
  required: false,
  ...over,
})

function draw(subject: SlotField, value: FieldValue) {
  const onChange = vi.fn()
  render(
    <FieldChip
      extensionId="git"
      field={subject}
      value={value}
      target={target}
      onChange={onChange}
    />,
  )
  return onChange
}

describe('FieldChip', () => {
  it('writes what is typed into a text field', () => {
    const onChange = draw(field({ kind: { kind: 'text' }, placeholder: 'feat/…' }), 'a')
    const input = screen.getByRole('textbox', { name: 'Name' }) as HTMLInputElement
    expect(input.value).toBe('a')
    expect(input.placeholder).toBe('feat/…')
    fireEvent.change(input, { target: { value: 'ab' } })
    expect(onChange).toHaveBeenCalledExactlyOnceWith('ab')
  })

  it.each([
    ['a text that matches its pattern', '^feat/', 'feat/x', 'false'],
    ['a text that does not', '^feat/', 'fix', 'true'],
    ['an empty text', '^feat/', '', 'false'],
    ['a pattern that is not a pattern', '(', 'fix', 'false'],
  ])('marks %s', (_name, pattern, value, invalid) => {
    draw(field({ kind: { kind: 'text' }, pattern }), value)
    expect(screen.getByRole('textbox', { name: 'Name' }).getAttribute('aria-invalid')).toBe(invalid)
  })

  it.each([
    ['on', true, 'true', false],
    ['off', false, 'false', true],
  ])('flips a toggle that is %s', (_name, value, checked, next) => {
    const onChange = draw(field({ kind: { kind: 'toggle', value: false } }), value)
    const toggle = screen.getByRole('switch', { name: 'Name' })
    expect(toggle.getAttribute('aria-checked')).toBe(checked)
    fireEvent.click(toggle)
    expect(onChange).toHaveBeenCalledExactlyOnceWith(next)
  })

  it.each(['select', 'multiselect'] as const)('draws a %s as a picker', (kind) => {
    draw(field({ kind: { kind, value: { kind: 'fixed', value: [] } } }), '')
    expect(screen.getByRole('button', { name: 'Name' })).toBeTruthy()
  })
})
