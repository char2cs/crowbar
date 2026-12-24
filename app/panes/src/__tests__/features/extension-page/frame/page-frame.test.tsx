import { act, fireEvent, render, waitFor } from '@testing-library/react'
import type { ComponentProps } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { PageFrame } from '@/features/extension-page/frame/page-frame'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { resetEntities } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import {
  actionAnswer,
  gitOwner,
  pageOf,
} from '@/__tests__/__fixtures__/extension-page/git-extension'

const fetched = vi.fn<typeof fetch>()

const props = (): ComponentProps<typeof PageFrame> => ({
  owner: gitOwner,
  entry: 'ui/index.html#review',
  paneId: 'buffer-1',
  title: 'Branch review',
  params: { threadId: 't1' },
  state: { view: 'files' },
  active: true,
  keepState: vi.fn(),
  keepTitle: vi.fn(),
  command: vi.fn(),
  open: vi.fn(() => true),
})

function mount() {
  const given = props()
  const view = render(<PageFrame {...given} />)
  const frame = () => view.container.querySelector('iframe')!
  return { ...view, given, frame, ...pageOf(frame()) }
}

const request = { kind: 'request', id: 3, method: 'git.diff', params: { path: 'a' } }

beforeEach(() => {
  resetEntities()
  fetched.mockReset()
  fetched.mockImplementation(() => actionAnswer(undefined, '{"n":1}'))
  vi.stubGlobal('fetch', fetched)
})
afterEach(() => vi.unstubAllGlobals())

describe('PageFrame', () => {
  it.each([
    ['sandbox', 'allow-scripts'],
    ['src', '/v1/ext/git/ui/index.html?t=ext.git.review#review'],
  ])('frames its own bundle with %s %s', (attribute, value) => {
    expect(mount().frame().getAttribute(attribute)).toBe(value)
  })

  it('mounts the page that registers with its params and saved state, then theme and settings', () => {
    const { register, sent, posted } = mount()
    register()
    expect(sent()[0]).toEqual({
      sdk: 1,
      kind: 'lifecycle',
      event: 'mount',
      paneId: 'buffer-1',
      params: { threadId: 't1' },
      state: { view: 'files' },
    })
    expect(sent().map((f) => f.kind)).toEqual(['lifecycle', 'theme', 'settings', 'lifecycle'])
    expect(sent()[3]).toMatchObject({ event: 'activate' })
    expect(posted.mock.calls.every((call) => (call as unknown[])[1] === '*')).toBe(true)
  })

  it('posts nothing for a message from another window', () => {
    const { say, sent } = mount()
    say({ kind: 'pane.register', typeId: 'ext.git.review' }, window)
    say(request, window)
    say(request, null)
    expect(sent()).toEqual([])
    expect(fetched).not.toHaveBeenCalled()
  })

  it('answers the page that asked', async () => {
    const { say, of } = mount()
    say(request)
    await waitFor(() => expect(of('response')).toHaveLength(1))
    expect(of('response')[0]).toMatchObject({ id: 3, result: { n: 1 } })
  })

  it('deactivates and activates with the latest saved state, and destroys on the way out', () => {
    const { register, say, sent, of, rerender, given, unmount } = mount()
    register()
    say({ kind: 'pane.setState', state: { view: 'conversation' } })
    rerender(<PageFrame {...given} state={{ view: 'conversation' }} active={false} />)
    expect(sent().at(-1)).toMatchObject({ event: 'deactivate', state: { view: 'conversation' } })
    rerender(<PageFrame {...given} state={{ view: 'conversation' }} active />)
    expect(sent().at(-1)).toMatchObject({ event: 'activate' })
    unmount()
    expect(of('lifecycle').at(-1)).toMatchObject({ event: 'destroy' })
  })

  it('sends the theme and settings again when they change', () => {
    const { register, of } = mount()
    register()
    act(() =>
      useSettingsStore.setState(({ settings }) => ({
        settings: { ...settings, theme: 'another' },
      })),
    )
    expect(of('theme')).toHaveLength(2)
    expect(of('settings')).toHaveLength(2)
  })

  it('sends the theme again when the root font variables change', async () => {
    const { register, of } = mount()
    register()

    await act(async () => {
      document.documentElement.style.setProperty('--editor-font-family', 'Menlo')
    })

    expect(of('theme').at(-1)).toMatchObject({ tokens: { 'font-mono': 'Menlo' } })
    document.documentElement.removeAttribute('style')
  })

  it('stops answering a frame that navigated away, until it is reloaded', () => {
    const { frame, say, sent, getByRole, container } = mount()
    fireEvent.load(frame())
    fireEvent.load(frame())
    expect(container.querySelector('iframe')).toBeNull()
    say(request)
    expect(sent()).toEqual([])
    expect(fetched).not.toHaveBeenCalled()
    fireEvent.click(getByRole('button', { name: 'Reload' }))
    expect(container.querySelector('iframe')).not.toBeNull()
  })
})
