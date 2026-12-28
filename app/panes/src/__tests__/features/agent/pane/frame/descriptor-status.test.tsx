import { render, screen, within } from '@testing-library/react'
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

const failedGlob = {
  rule: 'session.locate_glob',
  severity: 'error',
  path: 'session.locate.glob[0]',
  line: 12,
  message: 'glob must name the session id',
  hint: 'put {id} in the file name',
}
const unverifiedResume = {
  rule: 'session.resume_unverified',
  severity: 'warning',
  path: 'session.resume',
  line: 3,
  message: 'unverified',
}
const misplacedHook = {
  rule: 'hooks.in_config_injection',
  severity: 'error',
  path: 'config_injection[0]',
  line: 40,
  message: 'hooks belong in hooks_injection',
}
const OVERRIDES = '/home/me/.crowbar/descriptors'

const reports = [
  {
    name: 'marks a clean descriptor OK and one with an error Blocked, with where and how to fix',
    reports: [
      { id: 'claude', findings: [] },
      { id: 'codex', source: `${OVERRIDES}/codex.yaml`, findings: [failedGlob] },
    ],
    rows: {
      claude: { has: ['OK', 'shipped'], lacks: ['Blocked'] },
      codex: {
        has: [
          'Blocked',
          `${OVERRIDES}/codex.yaml`,
          'session.locate.glob[0] line 12: glob must name the session id',
          'Fix: put {id} in the file name',
        ],
        lacks: ['OK'],
      },
    },
  },
  {
    name: 'counts warnings without blocking',
    reports: [{ id: 'mine', findings: [unverifiedResume] }],
    rows: { mine: { has: ['1 warning'], lacks: ['Blocked'] } },
  },
  {
    name: 'shows a refused override as falling back to the shipped descriptor, with why',
    reports: [
      {
        id: 'claude',
        source: `${OVERRIDES}/claude.yaml`,
        fellBack: true,
        findings: [misplacedHook],
      },
    ],
    rows: {
      claude: {
        has: [
          'Override refused — using shipped',
          'config_injection[0] line 40: hooks belong in hooks_injection',
        ],
        lacks: ['Blocked'],
      },
    },
  },
]

describe('DescriptorStatus', () => {
  it.each(reports)('$name', async ({ reports: served, rows }) => {
    getDescriptorReportsFn.mockResolvedValue(served)
    render(<DescriptorStatus onRemove={vi.fn()} />)

    for (const [id, { has, lacks }] of Object.entries(rows)) {
      const row = await screen.findByTestId(`descriptor-${id}`)
      for (const text of has) expect(row).toHaveTextContent(text)
      for (const text of lacks) expect(within(row).queryByText(text)).not.toBeInTheDocument()
    }
  })

  it('offers Remove only on a custom descriptor blocked by errors', async () => {
    const onRemove = vi.fn()
    getDescriptorReportsFn.mockResolvedValue([
      { id: 'broken', custom: true, findings: [failedGlob] },
      { id: 'fine', custom: true, findings: [unverifiedResume] },
      { id: 'shipped', findings: [failedGlob] },
    ])
    render(<DescriptorStatus onRemove={onRemove} />)

    await userEvent.click(await screen.findByRole('button', { name: 'Remove broken' }))

    expect(onRemove).toHaveBeenCalledExactlyOnceWith({ id: 'broken', name: 'broken' })
    expect(screen.getAllByRole('button')).toHaveLength(1)
  })

  it('says so when the daemon cannot be reached', async () => {
    getDescriptorReportsFn.mockRejectedValue(new Error('offline'))
    render(<DescriptorStatus onRemove={vi.fn()} />)

    expect(await screen.findByText(/could not check the descriptors/i)).toBeInTheDocument()
  })
})
