import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ProviderColumnHeader } from '@/features/settings/components/tabs/provider/provider-column-header'

describe('ProviderColumnHeader', () => {
  it.each([['Installed'], ['Tools'], ['Enabled']])('titles the %s column', (title) => {
    render(<ProviderColumnHeader />)

    expect(screen.getByText(title)).toBeInTheDocument()
  })

  it('stays out of the accessibility tree', () => {
    render(<ProviderColumnHeader />)

    expect(screen.getByTestId('provider-columns-header')).toHaveAttribute('aria-hidden', 'true')
  })
})
