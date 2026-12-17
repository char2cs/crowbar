import { describe, expect, it } from 'vitest'
import type { ShellItem } from '@/features/agent/stores/lib/transcript-items'
import { shellRow } from '@/features/agent/trays/lib/shell-rows'

const shell = (over: Partial<ShellItem>): ShellItem =>
  ({
    id: 'i1',
    shellId: 'sh-1',
    shellKind: 'shell',
    command: 'npm run dev',
    status: 'running',
    startedAt: '2026-10-01T12:00:00Z',
    ...over,
  }) as ShellItem

describe('shellRow', () => {
  it.each([
    {
      name: 'shows the last line of a running shell’s output',
      over: { tail: 'a\nready  \n' },
      detail: 'ready',
    },
    {
      name: 'falls back to the command while a labelled shell is quiet',
      over: { label: 'Dev' },
      detail: 'npm run dev',
    },
    {
      name: 'says a quiet unlabelled shell is still managed',
      over: {},
      detail: 'opened by the agent, still managed',
    },
    {
      name: 'says Stopping while an end is asked for',
      over: { stopping: true },
      detail: 'Stopping…',
    },
    { name: 'names a stopped shell', over: { status: 'stopped' }, detail: 'Stopped' },
    {
      name: 'gives the exit code of a failed one',
      over: { status: 'failed', exitCode: 2 },
      detail: 'Exit 2',
    },
    { name: 'says Failed when no code came', over: { status: 'failed' }, detail: 'Failed' },
    {
      name: 'adds the summary to how it ended',
      over: { status: 'finished', exitCode: 0, summary: 'all good' },
      detail: 'Exit 0 · all good',
    },
  ] as const)('$name', ({ over, detail }) => {
    expect(shellRow(shell(over as Partial<ShellItem>)).detail).toBe(detail)
  })

  it.each([
    { over: { status: 'finished' }, status: 'done' },
    { over: { status: 'running' }, status: 'running' },
    { over: { status: 'stopped' }, status: 'stopped' },
  ] as const)('reports a $over.status shell as $status', ({ over, status }) => {
    expect(shellRow(shell(over as Partial<ShellItem>)).status).toBe(status)
  })

  it.each([
    { over: { label: 'Dev', command: 'x' }, label: 'Dev' },
    { over: { command: 'tail -f log' }, label: 'tail -f log' },
    { over: { command: '', shellKind: 'monitor' }, label: 'Monitor' },
    { over: { command: '' }, label: 'Shell' },
  ] as const)('labels it $label', ({ over, label }) => {
    expect(shellRow(shell(over as Partial<ShellItem>)).label).toBe(label)
  })

  it('lists where it runs, how long it may run and what it printed in the hint', () => {
    const row = shellRow(shell({ cwd: '/r', ref: '42', timeoutMs: 5000, tail: 'out' }))
    expect(row.hint).toBe('npm run dev\nin /r\nprocess 42\nStops after 5s\nout')
    expect(shellRow(shell({ persistent: true })).hint).toBe('npm run dev\nKeeps watching')
  })
})
