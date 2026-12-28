import { act, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('@/features/agent/api/provider/agent-providers-api', () => ({
  getDescriptorReports: vi.fn(),
}))

import { getDescriptorReports } from '@/features/agent/api/provider/agent-providers-api'
import type { DescriptorReport } from '@/features/agent/api/provider/descriptor-report'
import { useBlockedDescriptors } from '@/features/settings/hooks/device/use-blocked-descriptors'

const findings: DescriptorReport['findings'] = [
  { rule: 'r', severity: 'error', path: '', line: 0, message: 'bad' },
]
const broken = { id: 'broken', custom: true, findings }

async function mountOnFirstHost() {
  const view = renderHook(({ hostId }) => useBlockedDescriptors(hostId), {
    initialProps: { hostId: 'h1' },
  })
  await waitFor(() => expect(view.result.current.blocked).toEqual([broken]))
  return view
}

beforeEach(() => {
  vi.mocked(getDescriptorReports)
    .mockReset()
    .mockResolvedValue([broken, { id: 'shipped', findings }])
})

describe('useBlockedDescriptors', () => {
  it('reads the blocked custom descriptors again when asked to recheck', async () => {
    const { result } = await mountOnFirstHost()
    vi.mocked(getDescriptorReports).mockResolvedValue([])

    act(() => result.current.recheck())

    await waitFor(() => expect(result.current.blocked).toEqual([]))
  })

  it.each([
    ['is still reading', () => new Promise<never>(() => {})],
    ['cannot be read', () => Promise.reject(new Error('down'))],
  ])('lists none of the first host’s while the second %s', async (_name, answer) => {
    const { result, rerender } = await mountOnFirstHost()
    vi.mocked(getDescriptorReports).mockImplementation(answer)

    await act(async () => rerender({ hostId: 'h2' }))

    expect(getDescriptorReports).toHaveBeenLastCalledWith('h2')
    expect(result.current.blocked).toEqual([])
  })
})
