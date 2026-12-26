import { beforeEach, describe, expect, it, vi } from 'vitest'

interface FakeChannel {
  post: ReturnType<typeof vi.fn>
  onmessage: ((text: string) => void) | null
}

const win = window as unknown as { crowbar?: FakeChannel }

function sent(channel: FakeChannel): Record<string, unknown>[] {
  return channel.post.mock.calls.map(([text]) => JSON.parse(text as string))
}

describe('modal SDK', () => {
  let channel: FakeChannel

  beforeEach(async () => {
    vi.resetModules()
    channel = { post: vi.fn(), onmessage: null }
    win.crowbar = channel
  })

  it('takes its params from the lifecycle frame', async () => {
    const { modal } = await import('@/sdk/dialog/modal')
    expect(modal.params()).toEqual({})
    modal.setBusy(true)
    channel.onmessage?.(
      JSON.stringify({
        kind: 'lifecycle',
        paneId: 'p',
        event: 'mount',
        params: { folder: 'f1' },
        state: null,
      }),
    )
    expect(modal.params()).toEqual({ folder: 'f1' })
  })

  it.each([
    ['no result', undefined, { kind: 'modal.close' }],
    [
      'a full result',
      {
        value: 1,
        then: { kind: 'open-thread' },
        consent: 'discard-work-at-risk',
        'resume-consent': 'keep-work-at-risk',
      },
      {
        kind: 'modal.close',
        result: {
          value: 1,
          then: { kind: 'open-thread' },
          consent: 'discard-work-at-risk',
          'resume-consent': 'keep-work-at-risk',
        },
      },
    ],
  ])('closes with %s', async (_name, result, frame) => {
    const { modal } = await import('@/sdk/dialog/modal')
    modal.close(result as never)
    expect(sent(channel)).toEqual([{ sdk: 1, ...frame }])
  })

  it.each([
    ['a non-object', 'done'],
    ['an array', []],
    ['an unknown field', { vlaue: 1 }],
    ['an unknown consent', { consent: 'discard-everything' }],
    ['an unknown resume consent', { 'resume-consent': 'x' }],
  ])('refuses a result with %s', async (_name, result) => {
    const { modal } = await import('@/sdk/dialog/modal')
    expect(() => modal.close(result as never)).toThrow(TypeError)
    expect(sent(channel)).toEqual([])
  })

  it('sends busy and title', async () => {
    const { modal } = await import('@/sdk/dialog/modal')
    modal.setBusy(true)
    modal.setTitle('Delete repository?')
    expect(sent(channel)).toEqual([
      { sdk: 1, kind: 'modal.setBusy', busy: true },
      { sdk: 1, kind: 'modal.setTitle', title: 'Delete repository?' },
    ])
  })

  it.each([
    ['keeps it open', () => false, false],
    ['lets it close', () => Promise.resolve(true), true],
    ['closes when the handler throws', () => Promise.reject(new Error('x')), true],
  ])('answers a dismissal: %s', async (_name, handler, close) => {
    const { modal } = await import('@/sdk/dialog/modal')
    modal.onDismissRequest(handler)
    channel.onmessage?.(JSON.stringify({ kind: 'modal.dismissRequest' }))
    await vi.waitFor(() =>
      expect(sent(channel)).toContainEqual({ sdk: 1, kind: 'modal.dismissAnswer', close }),
    )
    expect(sent(channel)[0]).toEqual({ sdk: 1, kind: 'modal.onDismissRequest' })
  })
})
