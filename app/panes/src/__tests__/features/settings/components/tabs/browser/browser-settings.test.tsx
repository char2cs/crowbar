import { act, cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { BrowserSettings } from '@/features/settings/components/tabs/browser/browser-settings'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const api = vi.hoisted(() => ({
  capabilities: vi.fn(),
  clearData: vi.fn(),
}))
vi.mock('@/lib/browser/browser-bridge', () => ({ browserApi: api }))

const confirm = vi.hoisted(() => vi.fn())
vi.mock('@/components/ui/primitive-dialog/primitive-dialog', () => ({ primitiveConfirm: confirm }))

beforeEach(() => {
  api.capabilities.mockResolvedValue({ clearData: true })
  api.clearData.mockResolvedValue(undefined)
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

afterEach(() => {
  cleanup()
  vi.clearAllMocks()
})

describe('BrowserSettings', () => {
  it('stores the homepage the user types', async () => {
    render(<BrowserSettings />)
    await userEvent.type(screen.getByLabelText('Homepage'), 'example.com')
    expect(useSettingsStore.getState().settings.browserHomepage).toBe('example.com')
  })

  it.each([
    ['duckduckgo', false],
    ['custom', true],
  ] as const)('with the %s engine the custom search url row is shown: %s', (engine, shown) => {
    act(() =>
      useSettingsStore.setState({
        settings: { ...getDefaultSettingsSnapshot(), browserSearchEngine: engine },
      }),
    )
    render(<BrowserSettings />)
    expect(screen.queryByText('Custom Search URL') !== null).toBe(shown)
  })

  it('clears browsing data only after the user confirms', async () => {
    confirm.mockResolvedValueOnce(false).mockResolvedValueOnce(true)
    render(<BrowserSettings />)
    const button = await screen.findByRole('button', { name: /clear browsing data/i })
    await waitFor(() => expect((button as HTMLButtonElement).disabled).toBe(false))

    await userEvent.click(button)
    expect(api.clearData).not.toHaveBeenCalled()

    await userEvent.click(button)
    await waitFor(() => expect(api.clearData).toHaveBeenCalledTimes(1))
  })

  it('disables clearing and says why where the system cannot do it safely', async () => {
    api.capabilities.mockResolvedValue({ clearData: false })
    render(<BrowserSettings />)
    const button = await screen.findByRole('button', { name: /clear browsing data/i })
    expect((button as HTMLButtonElement).disabled).toBe(true)
    expect(screen.getByText(/would erase app data too/)).toBeTruthy()
    expect(api.clearData).not.toHaveBeenCalled()
  })
})
