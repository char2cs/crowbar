import { beforeEach, describe, expect, it } from 'vitest'
import { hostedPage } from '@/__tests__/__fixtures__/sdk/hosted-page'

let shell: ReturnType<typeof hostedPage>
let openThread: typeof import('@/sdk/host/open/open-thread').openThread

beforeEach(async () => {
  shell = hostedPage('ext.git.changes')
  ;({ openThread } = await import('@/sdk/host/open/open-thread'))
})

describe('openThread', () => {
  it.each([['a thread', 't1', { kind: 'shell.openThread', threadId: 't1' }]])(
    'posts its frame for %s and resolves on the answer',
    async (_, value, frame) => {
      const answered = openThread(value)
      expect(shell.posted).toEqual([{ sdk: 1, id: expect.any(Number), ...frame }])
      shell.answer({ result: null })
      await expect(answered).resolves.toBeUndefined()
    },
  )

  it('rejects with the sentence the shell refused it with', async () => {
    const answered = openThread('t1')
    shell.answer({ error: { code: 'Rejected', message: 'No such thing here.' } })
    await expect(answered).rejects.toThrow('No such thing here.')
  })

  it.each([
    ['nothing', ''],
    ['no text at all', undefined],
  ])('refuses %s with a sentence and posts nothing', async (_, value) => {
    await expect(openThread(value as string)).rejects.toMatchObject({
      code: 'InvalidParams',
      message: 'openThread takes the id of a thread.',
    })
    expect(shell.posted).toEqual([])
  })
})
