import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { AgentChoiceOption } from '@/features/agent/api/choice/agent-choice-option'
import { ChoiceButtons } from '@/features/agent/composer/choice/option/choice-buttons'

const allow: AgentChoiceOption = { id: 'a', kind: 'allow' }
const always: AgentChoiceOption = { id: 'g', kind: 'allow_always', label: 'Always allow' }
const deny: AgentChoiceOption = { id: 'd', kind: 'deny' }

function draw(options: AgentChoiceOption[], extra: { keyed?: boolean; busy?: boolean } = {}) {
  const onPick = vi.fn()
  render(
    <ChoiceButtons
      options={options}
      busy={extra.busy ?? false}
      keyed={extra.keyed}
      onPick={onPick}
    />,
  )
  return onPick
}

const names = () => screen.getAllByRole('button').map((button) => button.textContent)

describe('ChoiceButtons', () => {
  it('orders refusals first, grants next and the plain allow last', () => {
    draw([allow, always, deny])

    expect(names()).toEqual(['Deny', 'Always allow', 'Allow once'])
  })

  it.each([
    ['allow beside a grant', [allow, always], 'Allow once'],
    ['allow alone', [allow], 'Allow'],
    ['a labelled allow beside a grant', [{ ...allow, label: 'Go ahead' }, always], 'Go ahead'],
  ])('labels %s as %s', (_, options, label) => {
    draw(options)

    expect(screen.getByRole('button', { name: label })).toBeInTheDocument()
  })

  it.each([
    ['allow', allow, 'primary'],
    ['deny', deny, 'refuse'],
    ['decline', { id: 'x', kind: 'decline' }, 'refuse'],
    ['a grant', always, 'grant'],
  ])('gives %s the %s role', (_, option, role) => {
    draw([option])

    expect(screen.getByRole('button')).toHaveAttribute('data-role', role)
  })

  it('reports the picked option', async () => {
    const onPick = draw([allow, deny])

    await userEvent.setup().click(screen.getByRole('button', { name: 'Deny' }))

    expect(onPick).toHaveBeenCalledWith(deny)
  })

  it('disables every button while busy', () => {
    draw([allow, deny], { busy: true })

    expect(screen.getAllByRole('button').every((button) => button.hasAttribute('disabled'))).toBe(
      true,
    )
  })

  it.each([
    [true, ['Deny2', 'Allow1']],
    [false, ['Deny', 'Allow']],
  ])('shows the number keys when keyed is %s, by place in the given order', (keyed, expected) => {
    draw([allow, deny], { keyed })

    expect(names()).toEqual(expected)
  })
})
