import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { SettingSelect } from '@/features/settings/components/form/setting-select'

const options = [
  { value: 'a', label: 'Alpha' },
  { value: 'b', label: 'Beta' },
]

describe('SettingSelect', () => {
  it('shows the label of the selected value', () => {
    render(<SettingSelect options={options} value="b" onValueChange={vi.fn()} />)

    expect(screen.getByRole('combobox')).toHaveTextContent('Beta')
  })

  it('reports the option the user picks', async () => {
    const onValueChange = vi.fn()
    render(<SettingSelect options={options} value="a" onValueChange={onValueChange} />)

    await userEvent.click(screen.getByRole('combobox'))
    await userEvent.click(await screen.findByRole('option', { name: 'Beta' }))

    expect(onValueChange).toHaveBeenCalledWith('b', expect.anything())
  })
})
