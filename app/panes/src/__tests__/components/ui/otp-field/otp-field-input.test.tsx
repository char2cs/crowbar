import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { OtpField } from '@/components/ui/otp-field/otp-field'
import { OtpFieldInput } from '@/components/ui/otp-field/otp-field-input'

describe('OtpFieldInput', () => {
  it.each([['digit 1'], ['digit 2']])('renders input %s with spellcheck off', (label) => {
    render(
      <OtpField length={1}>
        <OtpFieldInput aria-label={label} />
      </OtpField>,
    )

    expect(screen.getByRole('textbox')).toHaveAttribute('spellcheck', 'false')
  })
})
