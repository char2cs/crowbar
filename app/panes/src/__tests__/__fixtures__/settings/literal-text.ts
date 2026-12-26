import { expect } from 'vitest'

export function expectLiteralText(field: HTMLElement): void {
  expect(field).toHaveAttribute('autocapitalize', 'off')
  expect(field).toHaveAttribute('autocorrect', 'off')
  expect(field).toHaveAttribute('spellcheck', 'false')
}
