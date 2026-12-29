import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { DescriptorStatus } from '@/features/agent/pane/frame/descriptor-status'

const { getDescriptorReportsFn } = vi.hoisted(() => ({ getDescriptorReportsFn: vi.fn() }))

vi.mock('@/features/agent/api/provider/agent-providers-api', () => ({
  getDescriptorReports: (...a: unknown[]) => getDescriptorReportsFn(...a),
}))

beforeEach(() => {
  getDescriptorReportsFn.mockReset()
})

const BROKEN = {
  id: 'broken',
  custom: true,
  findings: [{ rule: 'r', severity: 'error', path: '', line: 0, message: 'bad' }],
}

describe('DescriptorStatus', () => {
  it('lists what the daemon reports and passes Remove on', async () => {
    const onRemove = vi.fn()
    getDescriptorReportsFn.mockResolvedValue([BROKEN])
    render(<DescriptorStatus onRemove={onRemove} />)

    await userEvent.click(await screen.findByRole('button', { name: 'Remove broken' }))

    expect(onRemove).toHaveBeenCalledExactlyOnceWith({ id: 'broken', name: 'broken' })
  })

  it.each([
    ['is still checking', () => new Promise(() => {}), /checking descriptors/i],
    ['cannot reach the daemon', () => Promise.reject(new Error('offline')), /could not check/i],
  ])('says so while it %s', async (_name, answer, sentence) => {
    getDescriptorReportsFn.mockImplementation(answer)
    render(<DescriptorStatus onRemove={vi.fn()} />)

    expect(await screen.findByText(sentence)).toBeInTheDocument()
  })
})
