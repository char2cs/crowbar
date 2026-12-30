import { beforeEach, describe, expect, it } from 'vitest'
import { hostedPage } from '@/__tests__/__fixtures__/sdk/hosted-page'

let shell: ReturnType<typeof hostedPage>
let openSettings: typeof import('@/sdk/host/open/open-settings').openSettings

beforeEach(async () => {
  shell = hostedPage('ext.git.changes')
  ;({ openSettings } = await import('@/sdk/host/open/open-settings'))
})

describe('openSettings', () => {
  it('posts its frame and resolves on the answer', async () => {
    const answered = openSettings()
    expect(shell.posted).toEqual([{ sdk: 1, id: expect.any(Number), kind: 'shell.openSettings' }])
    shell.answer({ result: null })
    await expect(answered).resolves.toBeUndefined()
  })
})
