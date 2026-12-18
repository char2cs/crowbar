import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { EntryRow } from '@/features/console/components/entry-row'
import type { ConsoleEntry } from '@/features/console/lib/dock/console-entry'

const logEntry: ConsoleEntry = {
  id: 1,
  kind: 'log',
  record: {
    seq: 1,
    iso: '2026-10-04T14:02:14Z',
    level: 'info',
    component: '',
    msg: 'hello',
    fields: [],
  },
}

describe('EntryRow', () => {
  it.each([
    ['a log record', logEntry, 'hello'],
    ['raw text', { id: 2, kind: 'raw', text: 'odd line' } as ConsoleEntry, 'odd line'],
    ['a restart note', { id: 3, kind: 'restarted' } as ConsoleEntry, 'Daemon restarted'],
  ])('renders %s', (_case, entry, text) => {
    render(<EntryRow entry={entry} expanded={false} onToggle={() => {}} />)
    expect(screen.getByText(text)).toBeTruthy()
  })
})
