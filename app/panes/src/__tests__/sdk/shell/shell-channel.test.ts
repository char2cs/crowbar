import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { shellChannel } from '@/sdk/shell/shell-channel'

afterEach(() => {
  delete (window as unknown as Record<string, unknown>).crowbar
})

describe('shellChannel', () => {
  it.each([
    ['is null outside the shell', undefined, false],
    ['is null when the injected object cannot post', {}, false],
    ['is the injected channel inside the shell', { post: vi.fn(), onmessage: null }, true],
  ])('%s', (_name, injected, expected) => {
    ;(window as unknown as Record<string, unknown>).crowbar = injected
    expect(shellChannel() !== null).toBe(expected)
  })
})

describe('shellChannel in a framed page', () => {
  const parent = { postMessage: vi.fn() }
  const own = Object.getOwnPropertyDescriptor(window, 'parent')

  beforeEach(() => {
    Object.defineProperty(window, 'parent', { configurable: true, value: parent })
    parent.postMessage.mockClear()
  })
  afterEach(() => {
    if (own) Object.defineProperty(window, 'parent', own)
  })

  const receive = (data: unknown, source: unknown) => {
    const event = new MessageEvent('message', { data })
    Object.defineProperty(event, 'source', { value: source })
    window.dispatchEvent(event)
  }
  const listen = () => {
    const channel = shellChannel()
    const heard = vi.fn()
    if (channel) channel.onmessage = heard
    return heard
  }

  it('posts to the parent', () => {
    shellChannel()?.post('{"t":"ready"}')
    expect(parent.postMessage).toHaveBeenCalledExactlyOnceWith('{"t":"ready"}', '*')
  })

  it('delivers the parent message once, however often the channel is asked for', () => {
    const heard = listen()
    expect(shellChannel()).toBe(shellChannel())
    receive('hello', parent)
    expect(heard).toHaveBeenCalledExactlyOnceWith('hello')
  })

  it.each([
    ['another window', 'hello', {}],
    ['itself', 'hello', window],
    ['no window', 'hello', null],
    ['the parent without a string', { t: 'ready' }, parent],
  ])('ignores a message from %s', (_name, data, source) => {
    const heard = listen()
    receive(data, source)
    expect(heard).not.toHaveBeenCalled()
  })

  it('keeps the injected channel first', () => {
    const injected = { post: vi.fn(), onmessage: null }
    ;(window as unknown as Record<string, unknown>).crowbar = injected
    expect(shellChannel()).toBe(injected)
  })
})
