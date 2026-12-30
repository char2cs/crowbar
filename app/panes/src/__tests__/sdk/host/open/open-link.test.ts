import { beforeEach, describe, expect, it } from 'vitest'
import { hostedPage } from '@/__tests__/__fixtures__/sdk/hosted-page'

let shell: ReturnType<typeof hostedPage>
let openLink: typeof import('@/sdk/host/open/open-link').openLink

beforeEach(async () => {
  shell = hostedPage('ext.git.changes')
  ;({ openLink } = await import('@/sdk/host/open/open-link'))
})

describe('openLink', () => {
  it.each([
    [
      'an https address',
      'https://example.com/a?b=1',
      { kind: 'shell.openExternal', url: 'https://example.com/a?b=1' },
    ],
    [
      'an address with a space',
      'http://example.com/a b',
      { kind: 'shell.openExternal', url: 'http://example.com/a%20b' },
    ],
  ])('posts its frame for %s and resolves on the answer', async (_, value, frame) => {
    const answered = openLink(value)
    expect(shell.posted).toEqual([{ sdk: 1, id: expect.any(Number), ...frame }])
    shell.answer({ result: null })
    await expect(answered).resolves.toBeUndefined()
  })

  it('rejects with the sentence the shell refused it with', async () => {
    const answered = openLink('https://example.com/a?b=1')
    shell.answer({ error: { code: 'Rejected', message: 'No such thing here.' } })
    await expect(answered).rejects.toThrow('No such thing here.')
  })

  it.each([
    ['nothing', ''],
    ['a local file', 'file:///etc/passwd'],
    ['a script', 'javascript:alert(1)'],
    ['a bare host', 'example.com'],
    ['an address too long to open', `https://a.test/${'x'.repeat(2048)}`],
    ['no text at all', 7],
  ])('refuses %s with a sentence and posts nothing', async (_, value) => {
    await expect(openLink(value as string)).rejects.toMatchObject({
      code: 'InvalidParams',
      message: 'openLink takes an http or https address of at most 2048 characters.',
    })
    expect(shell.posted).toEqual([])
  })
})
