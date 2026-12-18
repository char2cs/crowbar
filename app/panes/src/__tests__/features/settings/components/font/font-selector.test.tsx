import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { FontSelector } from '@/features/settings/components/font/font-selector'

const OPTIONS = [
  { value: 'Geist Variable', label: 'Geist Variable' },
  { value: 'CalSansUI', label: 'CalSansUI' },
]

describe('FontSelector', () => {
  it('shows the selected font', () => {
    render(<FontSelector value="Geist Variable" fontOptions={OPTIONS} onChange={vi.fn()} />)

    expect(screen.getByRole('combobox')).toHaveTextContent('Geist Variable')
  })

  it('reports a picked font', async () => {
    const onChange = vi.fn()
    render(<FontSelector value="Geist Variable" fontOptions={OPTIONS} onChange={onChange} />)

    await userEvent.click(screen.getByRole('combobox'))
    await userEvent.click(await screen.findByRole('option', { name: /CalSansUI/ }))

    expect(onChange).toHaveBeenCalledWith('CalSansUI')
  })
})
