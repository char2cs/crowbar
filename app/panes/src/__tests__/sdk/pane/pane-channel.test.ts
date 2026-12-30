import { afterEach, describe, expect, it, vi } from 'vitest'
import { SHELL_BOOTSTRAP_SOURCE } from '@/__tests__/__fixtures__/sdk/shell-bootstrap'
import { PaneClient } from '@/sdk/pane/pane-client'
import type { PaneChannel } from '@/sdk/pane/pane-channel'

interface ShellPage {
  crowbar: { post: (text: string) => void }
  __crowbarReaddress: (generation: number) => void
}

class NotFoundRequest {
  status = 404
  open() {}
  send() {}
}

function bootstrapped(address: string) {
  const postMessage = vi.fn()
  window.history.replaceState({ kept: true }, '', address)
  vi.stubGlobal('XMLHttpRequest', NotFoundRequest)
  Object.assign(window, { __CROWBAR__: { api: '', token: 'ab12' }, ipc: { postMessage } })
  new Function(SHELL_BOOTSTRAP_SOURCE)()
  return { page: window as unknown as ShellPage, postMessage }
}

describe('PaneChannel', () => {
  it('carries a client frame out and a shell frame in', () => {
    const post = vi.fn()
    const channel: PaneChannel = { post, onmessage: null }
    const client = new PaneClient(channel, 'core.chat')
    const titles: string[] = []
    client.onTheme((tokens) => titles.push(Object.keys(tokens).join()))
    client.register()
    channel.onmessage?.(JSON.stringify({ sdk: 1, kind: 'theme', tokens: { 'color-bg': '#fff' } }))
    expect(post).toHaveBeenCalledOnce()
    expect(titles).toEqual(['color-bg'])
  })
})

describe('the channel of a page the shell bootstrapped', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('speaks with its new number once the shell readdresses it, also after a reload', () => {
    const { page, postMessage } = bootstrapped('/chat/index.html?g=1&type=x#here')
    page.crowbar.post('first')
    page.__crowbarReaddress(7)
    page.crowbar.post('second')
    expect(postMessage.mock.calls).toEqual([['ab12.1:first'], ['ab12.7:second']])

    const { pathname, search, hash } = window.location
    expect(pathname + search + hash).toBe('/chat/index.html?g=7&type=x#here')
    expect(window.history.state).toEqual({ kept: true })
    const reloaded = bootstrapped(window.location.href)
    reloaded.page.crowbar.post('third')
    expect(reloaded.postMessage.mock.calls).toEqual([['ab12.7:third']])
  })
})
