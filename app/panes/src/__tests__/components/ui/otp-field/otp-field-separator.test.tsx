import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { OtpField } from '@/components/ui/otp-field/otp-field'
import { OtpFieldInput } from '@/components/ui/otp-field/otp-field-input'
import { OtpFieldSeparator } from '@/components/ui/otp-field/otp-field-separator'

describe('OtpFieldSeparator', () => {
  it.each([[1], [3]])('renders a horizontal separator between %i-digit groups', (length) => {
    render(
      <OtpField length={length}>
        <OtpFieldInput aria-label="digit" />
        <OtpFieldSeparator />
      </OtpField>,
    )

    expect(screen.getByRole('separator')).toHaveAttribute('aria-orientation', 'horizontal')
  })
})
