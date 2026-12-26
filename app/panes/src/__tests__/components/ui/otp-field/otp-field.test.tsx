import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { OtpField } from '@/components/ui/otp-field/otp-field'
import { OtpFieldInput } from '@/components/ui/otp-field/otp-field-input'
import { OtpFieldSeparator } from '@/components/ui/otp-field/otp-field-separator'

describe('OtpField', () => {
  it.each([
    ['default', 'default'],
    ['lg', 'lg'],
  ] as const)('exposes size %s on the field', (size, expected) => {
    render(
      <OtpField length={2} size={size} data-testid="field">
        <OtpFieldInput aria-label="digit 1" />
        <OtpFieldSeparator />
        <OtpFieldInput aria-label="digit 2" />
      </OtpField>,
    )

    expect(screen.getByTestId('field')).toHaveAttribute('data-size', expected)
    expect(screen.getAllByRole('textbox')).toHaveLength(2)
  })
})
