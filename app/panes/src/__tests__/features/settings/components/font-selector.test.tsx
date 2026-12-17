import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { FontSelector } from '@/features/settings/components/font-selector'
import { useFontStore } from '@/features/settings/stores/font-store'

describe('FontSelector', () => {
  it.each([
    ['a ui font', 'Geist Variable', false],
    ['a monospace font', 'Geist Mono Variable', true],
  ])('shows the selected font for %s', (_name, value, monospaceOnly) => {
    act(() => useFontStore.setState({ availableFonts: [], monospaceFonts: [] }))

    render(<FontSelector value={value} onChange={vi.fn()} monospaceOnly={monospaceOnly} />)

    expect(screen.getByRole('combobox')).toHaveTextContent(value)
  })

  it('reports a picked font', async () => {
    const onChange = vi.fn()
    render(<FontSelector value="Geist Variable" onChange={onChange} />)

    await userEvent.click(screen.getByRole('combobox'))
    await userEvent.click(await screen.findByRole('option', { name: /CalSansUI/ }))

    expect(onChange).toHaveBeenCalledWith('CalSansUI')
  })

  it('replaces a font that is not available with the default', () => {
    const onChange = vi.fn()

    render(<FontSelector value="Nonexistent Font" onChange={onChange} monospaceOnly />)

    expect(onChange).toHaveBeenCalledWith('Geist Mono Variable')
  })
})
