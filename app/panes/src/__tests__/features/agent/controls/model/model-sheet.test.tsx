import { render } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { provider } from '@/__tests__/__fixtures__/chat/agent-chat'
import { enterSheetShell, leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'
import { ModelSheet } from '@/features/agent/controls/model/model-sheet'
import type { PermissionLevel } from '@/core/entities/wire/chat/permission-level'
import type { WishAnswer } from '@/sdk/wish/answer/wish-answer'

const agent = provider('one', 'Agent One', {
  modelSelect: true,
  effortSelect: true,
  models: ['small', 'large'],
  efforts: { small: ['low', 'high'], large: ['low', 'medium', 'high'] },
})

const LEVELS: PermissionLevel[] = ['guarded', 'full-auto']

type SheetProps = Parameters<typeof ModelSheet>[0]

function open(over: Partial<SheetProps> = {}) {
  const shell = enterSheetShell('models')
  const onPick = vi.fn()
  const draft = { hostId: 'local', level: 'guarded' as const, onPick }
  const permission = { wsId: 'w1', chatId: 'c1', levels: LEVELS, draft }
  const props: SheetProps = {
    catalogue: [agent],
    provider: agent,
    model: 'large',
    effort: 'high',
    permission,
    onSelectionChange: vi.fn(),
    close: vi.fn(),
    ...over,
  }
  render(<ModelSheet {...props} />)
  return { shell, onPick, props }
}

afterEach(leaveSheetShell)

describe('ModelSheet', () => {
  it('shows the models, the efforts of this one and the permission levels', () => {
    const { shell } = open()
    const wish = shell.wishOf('models')

    expect(wish).toMatchObject({
      providers: [{ id: 'one', title: 'Agent One', models: [{ id: 'small' }, { id: 'large' }] }],
      provider: 'one',
      model: 'large',
      effort: 'high',
      permission: 'guarded',
    })
    expect(wish.efforts.map(({ title }) => title)).toEqual(['Low', 'Medium', 'High'])
    expect(wish.permissions.map(({ id }) => id)).toEqual(['guarded', 'full-auto'])
  })

  it('has nothing chosen before there is a model', () => {
    const { shell } = open({ provider: undefined, model: '', effort: '', permission: undefined })
    const { model, effort, permission, permissions } = shell.wishOf('models')
    expect({ model, effort, permission, permissions }).toEqual({ permissions: [] })
  })

  it.each<{
    name: string
    answer: WishAnswer
    effort?: string
    selected: string[][]
    closes: number
  }>([
    {
      name: 'a model keeps an effort it offers',
      answer: { kind: 'pickModel', provider: 'one', model: 'small' },
      selected: [['one', 'small', 'high']],
      closes: 1,
    },
    {
      name: 'a model without this effort takes its first',
      answer: { kind: 'pickModel', provider: 'one', model: 'small' },
      effort: 'medium',
      selected: [['one', 'small', 'low']],
      closes: 1,
    },
    {
      name: 'a model of nobody changes nothing',
      answer: { kind: 'pickModel', provider: 'gone', model: 'small' },
      selected: [],
      closes: 0,
    },
    {
      name: 'an effort changes only the effort',
      answer: { kind: 'pickEffort', effort: 'low' },
      selected: [['one', 'large', 'low']],
      closes: 0,
    },
    { name: 'closing closes', answer: { kind: 'closed' }, selected: [], closes: 1 },
  ])('$name', async ({ answer, effort = 'high', selected, closes }) => {
    const { shell, props } = open({ effort })

    await shell.answer(answer)

    expect(vi.mocked(props.onSelectionChange).mock.calls).toEqual(selected)
    expect(props.close).toHaveBeenCalledTimes(closes)
  })

  it.each([
    ['full-auto', [['full-auto']]],
    ['made-up', []],
  ])('takes the permission level %s only when it is offered', async (permission, picked) => {
    const { shell, onPick } = open()

    await shell.answer({ kind: 'pickPermission', permission })

    expect(onPick.mock.calls).toEqual(picked)
  })
})
