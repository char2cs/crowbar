import { beforeEach, describe, expect, it } from 'vitest'
import { goneThreadRefusal } from '@/features/agent/chat/send/gone-thread'
import { resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { seedHomeTree } from '@/__tests__/__fixtures__/entities/sidebar-entities'

beforeEach(() => {
  resetHostWorld()
  const chat = (id: string) => ({ id, title: id, order: 0, repoId: '' })
  seedHomeTree('p1', { chats: [chat('t1'), chat('t2')] })
})

describe('goneThreadRefusal', () => {
  const REFUSED = '“Ledger” was removed. Take it out of your message and send it again.'

  it.each([
    ['no thread', 'hello', undefined],
    ['a thread that is there', 'see [Ledger](chats/t2)', undefined],
    ['a removed one', 'see [Ledger](chats/gone)', REFUSED],
    ['a removed one in a list', '- a\n- **see [Ledger](chats/gone)**', REFUSED],
    ['a removed one in code', '`[Ledger](chats/gone)`', undefined],
    ['a file of a removed one', '[a.png](chats/gone/attachments/a.png)', undefined],
  ])('reads %s', (_, markdown, refusal) => {
    expect(goneThreadRefusal(markdown, 't1')).toBe(refusal)
  })
})
