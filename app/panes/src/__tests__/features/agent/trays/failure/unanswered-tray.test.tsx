import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { UnansweredTray } from '@/features/agent/trays/failure/unanswered-tray'

const sendOf = (text: string) => ({ requestId: `id-${text}`, wsId: 'ws', text })

describe('UnansweredTray', () => {
  it.each([
    { name: 'nothing when everything was answered', texts: [] },
    { name: 'one message', texts: ['ship it'] },
    { name: 'every message, oldest first', texts: ['first', 'second'] },
  ])('shows $name', ({ texts }) => {
    const sends = texts.map(sendOf)
    render(<UnansweredTray wsId="ws" chatId="c1" sends={sends} onEdit={() => {}} />)
    const rows = screen.queryAllByRole('listitem').map((row) => row.textContent)
    expect(rows).toEqual(texts)
    expect(screen.queryAllByTestId('agent-failed-hint')).toHaveLength(texts.length > 0 ? 1 : 0)
  })
})
