import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { ResolvedTray } from '@/features/agent/trays/queue/resolved-tray'
import { askItem } from '@/__tests__/__fixtures__/transcript/ledger-rows'

const decided = (id: string, kind: string, label: string) =>
  askItem({
    id,
    pending: false,
    resolution: 'answered',
    options: [{ id: 'o', kind, label }],
    answeredOptionIds: ['o'],
  }).choice

describe('ResolvedTray', () => {
  it('folds decided asks into one line that opens to one row per decision', () => {
    const choices = [
      decided('a1', 'allow', 'Allow'),
      decided('a2', 'allow', 'Allow'),
      decided('a3', 'deny', 'Deny'),
    ]
    render(<ResolvedTray choices={choices} />)
    const toggle = screen.getByRole('button', { name: /3 requests answered/ })
    expect(toggle).toHaveTextContent('Show')
    expect(toggle).toHaveAttribute('aria-expanded', 'false')
    expect(screen.queryAllByRole('listitem')).toHaveLength(0)
    fireEvent.click(toggle)
    expect(toggle).toHaveTextContent('Hide')
    expect(toggle).toHaveTextContent('2 allowed · 1 denied')
    expect(screen.getAllByRole('listitem').map((li) => li.firstChild?.textContent)).toEqual([
      'Allowed',
      'Allowed',
      'Denied',
    ])
  })

  it('claims neither an allow nor a terminal answer for an ask settled elsewhere', () => {
    const settled = askItem({ id: 'a1', pending: false, resolution: 'proceeded' }).choice
    render(<ResolvedTray choices={[settled]} />)
    fireEvent.click(screen.getByRole('button', { name: /1 request closed/ }))
    expect(screen.getByRole('button')).toHaveTextContent('1 not answered')
    expect(screen.getByRole('listitem').firstChild).toHaveTextContent('Not answered here')
  })

  it.each([
    {
      name: 'says one request in the singular',
      choices: [decided('a1', 'choice', 'Blue')],
      said: /1 request answered/,
    },
    { name: 'renders nothing without a decision', choices: [], said: null },
  ])('$name', ({ choices, said }) => {
    const { container } = render(<ResolvedTray choices={choices} />)
    expect(screen.queryByRole('button', { name: said ?? /./ }) !== null).toBe(said !== null)
    expect(container.childElementCount === 0).toBe(said === null)
  })
})
