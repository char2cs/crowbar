import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/agent/api/provider/agent-providers-api', () => ({
  uploadDescriptor: vi.fn(),
  listGlobalProviders: vi.fn(),
}))
vi.mock('@/features/window/stores/notice/toast-store', () => ({
  toast: { error: vi.fn(), success: vi.fn() },
}))
vi.mock('@/lib/errors/report', () => ({ report: vi.fn() }))

<<<<<<< HEAD:app/panes/src/__tests__/features/settings/hooks/device/use-descriptor-upload.test.ts
import { listGlobalProviders, uploadDescriptor } from '@/features/agent/api/provider/agent-providers-api'
import { useDescriptorUpload } from '@/features/settings/hooks/device/use-descriptor-upload'
=======
import { listGlobalProviders, uploadDescriptor } from '@/features/agent/api/provider/agent-providers-api'
import { useDescriptorUpload } from '@/features/settings/hooks/device/use-descriptor-upload'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/settings/hooks/use-descriptor-upload.test.ts
import { useAgentProvidersStore } from '@/features/settings/stores/agent-providers-store'
import { toast } from '@/features/window/stores/notice/toast-store'
import { report } from '@/lib/errors/report'

const file = new File(['id: custom'], 'custom.yaml')

beforeEach(() => {
  vi.mocked(uploadDescriptor).mockReset()
  vi.mocked(listGlobalProviders).mockReset().mockResolvedValue([])
  vi.mocked(toast.error).mockReset()
  vi.mocked(toast.success).mockReset()
  vi.mocked(report).mockReset()
  useAgentProvidersStore.setState({ providers: [], status: 'idle' })
})

describe('useDescriptorUpload', () => {
  it('announces the added agent and bumps the refresh key', async () => {
    vi.mocked(uploadDescriptor).mockResolvedValue({ id: 'custom', findings: [] })
    const { result } = renderHook(() => useDescriptorUpload())

    await act(() => result.current.upload(file))

    expect(toast.success).toHaveBeenCalledWith('Agent added', expect.stringContaining('custom'))
    expect(result.current.descriptorRefresh).toBe(1)
    expect(result.current.uploading).toBe(false)
    expect(useAgentProvidersStore.getState().status).toBe('ready')
  })

  it.each([['bad yaml'], ['quota exceeded']])(
    'reports a rejected upload (%s) and stops uploading',
    async (reason) => {
      vi.mocked(uploadDescriptor).mockRejectedValue(new Error(reason))
      const { result } = renderHook(() => useDescriptorUpload())

      await act(() => result.current.upload(file))

      expect(report).toHaveBeenCalledWith(expect.any(Error), { action: 'Could not add agent' })
      expect(result.current.uploading).toBe(false)
    },
  )

  it('says the list could not be refreshed when the reload fails', async () => {
    vi.mocked(uploadDescriptor).mockResolvedValue({ id: 'custom', findings: [] })
    vi.mocked(listGlobalProviders).mockRejectedValue(new Error('down'))
    const { result } = renderHook(() => useDescriptorUpload())

    await act(() => result.current.upload(file))

    await waitFor(() =>
      expect(toast.error).toHaveBeenCalledWith('Could not refresh agents', expect.any(String)),
    )
    expect(useAgentProvidersStore.getState().status).toBe('failed')
  })
})
