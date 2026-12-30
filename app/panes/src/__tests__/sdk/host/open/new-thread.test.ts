import { beforeEach, describe, expect, it } from 'vitest'
import { hostedPage } from '@/__tests__/__fixtures__/sdk/hosted-page'
import type { NewThreadRequest } from '@/sdk/host/open/new-thread-request'

let shell: ReturnType<typeof hostedPage>
let newThread: typeof import('@/sdk/host/open/new-thread').newThread

beforeEach(async () => {
  shell = hostedPage('ext.workflow.step')
  ;({ newThread } = await import('@/sdk/host/open/new-thread'))
})

describe('newThread', () => {
  it.each<[string, NewThreadRequest | undefined, object]>([
    ['nothing named', undefined, {}],
    ['a row', { folderId: 'f1' }, { folderId: 'f1' }],
    [
      'a flow of the page’s extension',
      { flow: 'change' },
      { flow: { ext: 'workflow', id: 'change' } },
    ],
    ['a text filled in', { text: 'Step 2 failed:\nexit 1' }, { text: 'Step 2 failed:\nexit 1' }],
  ])('posts its frame for %s and resolves on the answer', async (_, request, fields) => {
    const answered = newThread(request)
    expect(shell.posted).toStrictEqual([
      { sdk: 1, id: expect.any(Number), kind: 'shell.newThread', ...fields },
    ])
    shell.answer({ result: null })
    await expect(answered).resolves.toBeUndefined()
  })

  it.each<[string, unknown, string]>([
    ['no object', 'f1', 'newThread takes an object with folderId, flow and text.'],
    ['null', null, 'newThread takes an object with folderId, flow and text.'],
    ['an empty row', { folderId: '' }, 'newThread takes folderId as the id of a row.'],
    ['an empty flow', { flow: '' }, 'newThread takes flow as the id of one of your flows.'],
    ['a text that is none', { text: 7 }, 'newThread takes text as text of at most 65536 bytes.'],
    [
      'a text too long',
      { text: 'é'.repeat(32_769) },
      'newThread takes text as text of at most 65536 bytes.',
    ],
  ])('refuses %s with a sentence and posts nothing', async (_, request, message) => {
    await expect(newThread(request as NewThreadRequest)).rejects.toMatchObject({
      code: 'InvalidParams',
      message,
    })
    expect(shell.posted).toEqual([])
  })
})
