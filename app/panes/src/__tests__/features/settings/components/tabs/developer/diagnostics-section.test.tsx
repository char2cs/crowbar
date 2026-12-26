import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/lib/diagnostic/diagnostics-export', () => ({ exportDiagnostics: vi.fn() }))
vi.mock('@/features/window/stores/notice/toast-store', () => ({ toast: { success: vi.fn() } }))
vi.mock('@/lib/errors/report', () => ({ report: vi.fn() }))

import { DiagnosticsSection } from '@/features/settings/components/tabs/developer/diagnostics-section'
import { toast } from '@/features/window/stores/notice/toast-store'
import { exportDiagnostics } from '@/lib/diagnostic/diagnostics-export'
import { report } from '@/lib/errors/report'

beforeEach(() => vi.clearAllMocks())

describe('DiagnosticsSection', () => {
  it('announces where the bundle was saved', async () => {
    vi.mocked(exportDiagnostics).mockResolvedValue('/home/me/Downloads/diag.zip')
    render(<DiagnosticsSection />)

    await userEvent.click(screen.getByRole('button', { name: 'Export diagnostics' }))

    await waitFor(() =>
      expect(toast.success).toHaveBeenCalledWith(
        'Diagnostics exported',
        '/home/me/Downloads/diag.zip',
      ),
    )
    expect(screen.getByRole('button', { name: 'Export diagnostics' })).toBeEnabled()
  })

  it('reports a failed export and re-enables the button', async () => {
    vi.mocked(exportDiagnostics).mockRejectedValue(new Error('no space'))
    render(<DiagnosticsSection />)

    await userEvent.click(screen.getByRole('button', { name: 'Export diagnostics' }))

    await waitFor(() => expect(report).toHaveBeenCalled())
    expect(screen.getByRole('button', { name: 'Export diagnostics' })).toBeEnabled()
  })
})
