import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const api = vi.hoisted(() => ({ capabilities: vi.fn(), clearData: vi.fn() }))
vi.mock('@/lib/browser/browser-bridge', () => ({ browserApi: api }))
const confirm = vi.hoisted(() => vi.fn())
vi.mock('@/components/ui/primitive-dialog/primitive-dialog', () => ({ primitiveConfirm: confirm }))
vi.mock('@/features/window/stores/notice/toast-store', () => ({ toast: { success: vi.fn() } }))

import { ClearBrowsingDataSettingRow } from '@/features/settings/components/tabs/browser/clear-browsing-data-setting-row'
import { toast } from '@/features/window/stores/notice/toast-store'

const clearButton = () => screen.findByRole('button', { name: 'Clear browsing data' })

beforeEach(() => {
  api.capabilities.mockResolvedValue({ clearData: true })
  api.clearData.mockResolvedValue(undefined)
  confirm.mockResolvedValue(true)
})

afterEach(() => {
  cleanup()
  vi.clearAllMocks()
})

describe('ClearBrowsingDataSettingRow', () => {
  it('clears after confirmation and says so', async () => {
    render(<ClearBrowsingDataSettingRow />)
    const button = await clearButton()
    await waitFor(() => expect(button).toBeEnabled())

    await userEvent.click(button)

    await waitFor(() => expect(toast.success).toHaveBeenCalled())
    expect(api.clearData).toHaveBeenCalledTimes(1)
  })

  it('does not claim success when clearing fails', async () => {
    api.clearData.mockRejectedValue(new Error('locked'))
    render(<ClearBrowsingDataSettingRow />)
    const button = await clearButton()
    await waitFor(() => expect(button).toBeEnabled())

    await userEvent.click(button)

    await waitFor(() => expect(api.clearData).toHaveBeenCalled())
    expect(toast.success).not.toHaveBeenCalled()
  })

  it.each([
    ['the capability is false', () => api.capabilities.mockResolvedValue({ clearData: false })],
    ['the capability check fails', () => api.capabilities.mockRejectedValue(new Error('x'))],
  ])('stays disabled when %s', async (_name, arrange) => {
    arrange()
    render(<ClearBrowsingDataSettingRow />)

    expect(await clearButton()).toBeDisabled()
    await waitFor(() => expect(screen.getByText(/would erase app data too/)).toBeInTheDocument())
  })
})
