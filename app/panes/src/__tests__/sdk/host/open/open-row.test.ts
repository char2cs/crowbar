import { beforeEach, describe, expect, it } from 'vitest'
import { hostedPage } from '@/__tests__/__fixtures__/sdk/hosted-page'

let shell: ReturnType<typeof hostedPage>
let openRow: typeof import('@/sdk/host/open/open-row').openRow

beforeEach(async () => {
  shell = hostedPage('ext.git.changes')
  ;({ openRow } = await import('@/sdk/host/open/open-row'))
})

describe('openRow', () => {
  it.each([['a folder', 'f1', { kind: 'shell.openRow', folderId: 'f1' }]])(
    'posts its frame for %s and resolves on the answer',
    async (_, value, frame) => {
      const answered = openRow(value)
      expect(shell.posted).toEqual([{ sdk: 1, id: expect.any(Number), ...frame }])
      shell.answer({ result: null })
      await expect(answered).resolves.toBeUndefined()
    },
  )

  it('rejects with the sentence the shell refused it with', async () => {
    const answered = openRow('f1')
    shell.answer({ error: { code: 'Rejected', message: 'No such thing here.' } })
    await expect(answered).rejects.toThrow('No such thing here.')
  })

  it.each([
    ['nothing', ''],
    ['no text at all', null],
  ])('refuses %s with a sentence and posts nothing', async (_, value) => {
    await expect(openRow(value as string)).rejects.toMatchObject({
      code: 'InvalidParams',
      message: 'openRow takes the id of a row.',
    })
    expect(shell.posted).toEqual([])
  })
})
