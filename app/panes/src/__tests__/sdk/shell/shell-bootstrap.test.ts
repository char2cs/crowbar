import { afterEach, describe, expect, it, vi } from 'vitest'
import { SHELL_BOOTSTRAP_SOURCE } from '@/__tests__/__fixtures__/sdk/shell-bootstrap'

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

describe('a page the shell bootstrapped', () => {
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
