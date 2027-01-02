import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { TrayRow } from '@/features/agent/trays/row/tray-row'
import { TrayRowView } from '@/features/agent/trays/row/tray-row-view'

const row = (kind: TrayRow['kind'], status: TrayRow['status']): TrayRow => ({
  id: `${kind}-1`,
  kind,
  label: kind,
  detail: 'working on it',
  status,
  startedAt: '2026-12-05T12:00:00Z',
  endedAt: status === 'running' ? undefined : '2026-12-05T12:00:05Z',
})

describe('TrayRowView', () => {
  it.each([
    ['subagent', 'running', 1],
    ['shell', 'running', 1],
    ['monitor', 'running', 1],
    ['subagent', 'done', 0],
  ] as const)(
    'a %s that is %s shows %i spinner in the color of its words',
    (kind, status, count) => {
      render(<TrayRowView row={row(kind, status)} />)
      const spinners = screen.queryAllByRole('status', { name: 'Loading' })
      expect(spinners).toHaveLength(count)
      for (const spinner of spinners) expect(spinner.style.color).toBe('inherit')
    },
  )
})
