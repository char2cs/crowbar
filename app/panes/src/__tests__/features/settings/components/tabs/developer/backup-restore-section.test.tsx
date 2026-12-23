import { act, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/window/stores/notice/toast-store', () => ({
  toast: { success: vi.fn(), error: vi.fn() },
}))
vi.mock('@/components/ui/primitive-dialog/primitive-dialog', () => ({ primitiveConfirm: vi.fn() }))
vi.mock('@/features/settings/lib/transfer/settings-download', () => ({
  downloadSettingsFile: vi.fn(),
}))

import { primitiveConfirm } from '@/components/ui/primitive-dialog/primitive-dialog'
import { BackupRestoreSection } from '@/features/settings/components/tabs/developer/backup-restore-section'
import { getDefaultSettingsSnapshot } from '@/features/settings/config/default-settings'
import { downloadSettingsFile } from '@/features/settings/lib/transfer/settings-download'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { toast } from '@/features/window/stores/notice/toast-store'

beforeEach(() => {
  vi.clearAllMocks()
  act(() => useSettingsStore.setState({ settings: getDefaultSettingsSnapshot() }))
})

const importFile = (contents: string) =>
  userEvent.upload(
    document.querySelector('input[type=file]') as HTMLInputElement,
    new File([contents], 'crowbar-settings.json', { type: 'application/json' }),
  )

describe('BackupRestoreSection', () => {
  it('exports the current settings', async () => {
    render(<BackupRestoreSection />)

    await userEvent.click(screen.getByRole('button', { name: 'Export settings' }))

    expect(downloadSettingsFile).toHaveBeenCalledWith(useSettingsStore.getState().settings)
    expect(toast.success).toHaveBeenCalledWith('Settings exported', expect.any(String))
  })

  it.each([
    ['a valid export', JSON.stringify({ fontSize: 17 }), 'success', 'Settings imported'],
    ['an unrecognised file', JSON.stringify({ nothing: 1 }), 'error', 'Import failed'],
  ] as const)('imports %s', async (_name, contents, kind, title) => {
    render(<BackupRestoreSection />)

    await importFile(contents)

    await waitFor(() => expect(toast[kind]).toHaveBeenCalledWith(title, expect.any(String)))
  })

  it.each([
    ['confirmed', true, 1],
    ['declined', false, 0],
  ])('resets only when %s', async (_name, confirmed, resets) => {
    vi.mocked(primitiveConfirm).mockResolvedValue(confirmed)
    await useSettingsStore.getState().updateSetting('fontSize', 21)
    render(<BackupRestoreSection />)

    await userEvent.click(screen.getByRole('button', { name: 'Reset all settings' }))

    await waitFor(() => expect(primitiveConfirm).toHaveBeenCalled())
    await waitFor(() =>
      expect(useSettingsStore.getState().settings.fontSize).toBe(
        resets ? getDefaultSettingsSnapshot().fontSize : 21,
      ),
    )
  })
})
