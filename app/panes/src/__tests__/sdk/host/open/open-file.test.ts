import { beforeEach, describe, expect, it } from 'vitest'
import { hostedPage } from '@/__tests__/__fixtures__/sdk/hosted-page'

let shell: ReturnType<typeof hostedPage>
let openFile: typeof import('@/sdk/host/open/open-file').openFile

beforeEach(async () => {
  shell = hostedPage('ext.git.changes')
  ;({ openFile } = await import('@/sdk/host/open/open-file'))
})

describe('openFile', () => {
  it.each([
    ['a file in a folder', 'src/main.go', { kind: 'shell.openFile', path: 'src/main.go' }],
    ['a name with dots in it', 'a..b/.env', { kind: 'shell.openFile', path: 'a..b/.env' }],
  ])('posts its frame for %s and resolves on the answer', async (_, value, frame) => {
    const answered = openFile(value)
    expect(shell.posted).toEqual([{ sdk: 1, id: expect.any(Number), ...frame }])
    shell.answer({ result: null })
    await expect(answered).resolves.toBeUndefined()
  })

  it('rejects with the sentence the shell refused it with', async () => {
    const answered = openFile('src/main.go')
    shell.answer({ error: { code: 'Rejected', message: 'No such thing here.' } })
    await expect(answered).rejects.toThrow('No such thing here.')
  })

  it.each([
    ['nothing', ''],
    ['blank text', '  '],
    ['an absolute path', '/etc/passwd'],
    ['a way out', '../x'],
    ['a way out further in', 'a/../../x'],
    ['no text at all', 7],
  ])('refuses %s with a sentence and posts nothing', async (_, value) => {
    await expect(openFile(value as string)).rejects.toMatchObject({
      code: 'InvalidParams',
      message: "openFile takes a path below the Space's root, such as src/main.go.",
    })
    expect(shell.posted).toEqual([])
  })
})
