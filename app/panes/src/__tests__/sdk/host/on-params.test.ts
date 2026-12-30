import { beforeEach, describe, expect, it, vi } from 'vitest'
import { hostedPage } from '@/__tests__/__fixtures__/sdk/hosted-page'

let shell: ReturnType<typeof hostedPage>
let onParams: typeof import('@/sdk/host/on-params').onParams
let page: typeof import('@/sdk/page-api').page

beforeEach(async () => {
  shell = hostedPage('ext.workflow.step')
  ;({ onParams } = await import('@/sdk/host/on-params'))
  ;({ page } = await import('@/sdk/page-api'))
})

type Sent = [event: string, params: Record<string, string>]

const send = ([event, params]: Sent) =>
  shell.deliver({ kind: 'lifecycle', event, paneId: 'p1', params, state: null })

describe('onParams', () => {
  it.each<[string, Sent[], Sent[], Record<string, string>[]]>([
    ['nothing of the first params', [], [['mount', { step: 'a' }]], []],
    ['other params', [['mount', { step: 'a' }]], [['activate', { step: 'b' }]], [{ step: 'b' }]],
    ['the same params again', [['mount', { step: 'a' }]], [['activate', { step: 'a' }]], []],
    [
      'a param taken away',
      [['mount', { step: 'a', run: '1' }]],
      [['activate', { step: 'a' }]],
      [{ step: 'a' }],
    ],
    [
      'params where there were none',
      [['mount', {}]],
      [['deactivate', { step: 'a' }]],
      [{ step: 'a' }],
    ],
    [
      'nothing of a pane put away',
      [['mount', { step: 'a' }]],
      [
        ['park', {}],
        ['destroy', {}],
        ['activate', { step: 'a' }],
      ],
      [],
    ],
    [
      'each change once',
      [['mount', { step: 'a' }]],
      [
        ['activate', { step: 'b' }],
        ['deactivate', { step: 'b' }],
        ['activate', { step: 'a' }],
      ],
      [{ step: 'b' }, { step: 'a' }],
    ],
  ])('tells %s', (_, before, after, told) => {
    page()
    before.forEach(send)
    const listener = vi.fn()
    onParams(listener)
    after.forEach(send)
    expect(listener.mock.calls.map(([params]) => params)).toEqual(told)
  })

  it('stops telling once unsubscribed', () => {
    const listener = vi.fn()
    const stop = onParams(listener)
    send(['mount', { step: 'a' }])
    stop()
    send(['activate', { step: 'b' }])
    expect(listener).not.toHaveBeenCalled()
  })
})
