import { fireEvent, render } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { resetEntities, seedProjects } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'
import { LinkWorkspaceContext } from '@/lib/markdown/markdown-link'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'
import { BlockRendererFrame } from '@/features/agent/composer/slot/block-renderer-frame'

const RENDERER = { extensionId: 'draw', lang: 'sketch', entry: 'ui/block.html' }

function sourceOf(frame: HTMLIFrameElement) {
  const { hash } = new URL(frame.src)
  expect(hash.startsWith('#source=')).toBe(true)
  return decodeURIComponent(hash.slice('#source='.length))
}

describe('BlockRendererFrame', () => {
  it('draws the bundle entry of the extension in a sandboxed frame', () => {
    render(<BlockRendererFrame renderer={RENDERER} source="raw" />)
    const frame = document.querySelector('iframe')!
    expect(new URL(frame.src).pathname).toBe('/panes/ext/draw/ui/block.html')
    expect(frame.getAttribute('sandbox')).toBe('allow-scripts')
  })

  it.each([
    ['line breaks', 'a\nb\r\n\tc'],
    ['a hash and a query', '# title ?q=1&r=2#end'],
    ['quotes and markup', `"double" 'single' <b>\\</b>`],
    ['percent escapes', '100% %2F %2e..'],
  ])('carries the exact text with %s in the fragment only', (_name, text) => {
    render(<BlockRendererFrame renderer={RENDERER} source={text} />)
    const frame = document.querySelector('iframe')!
    expect(sourceOf(frame)).toBe(text)
    expect(new URL(frame.src).search).toBe('')
  })

  it('keeps the frame and changes only the fragment while the text grows', () => {
    const view = render(<BlockRendererFrame renderer={RENDERER} source="one" />)
    const frame = document.querySelector('iframe')!
    const [entry] = frame.src.split('#')
    fireEvent.load(frame)
    view.rerender(<BlockRendererFrame renderer={RENDERER} source={'one\ntwo'} />)
    expect(document.querySelector('iframe')).toBe(frame)
    expect(frame.src.split('#')[0]).toBe(entry)
    expect(sourceOf(frame)).toBe('one\ntwo')
  })

  it('holds text that changes before the first load and then shows the newest', () => {
    const view = render(<BlockRendererFrame renderer={RENDERER} source="one" />)
    const frame = document.querySelector('iframe')!
    for (const text of ['one two', 'one two three']) {
      view.rerender(<BlockRendererFrame renderer={RENDERER} source={text} />)
    }
    expect(sourceOf(frame)).toBe('one')
    fireEvent.load(frame)
    expect(document.querySelector('iframe')).toBe(frame)
    expect(sourceOf(frame)).toBe('one two three')
  })

  it('makes a new frame for another renderer and holds its text again', () => {
    const view = render(<BlockRendererFrame renderer={RENDERER} source="one" />)
    const first = document.querySelector('iframe')!
    fireEvent.load(first)
    const other = { ...RENDERER, extensionId: 'plot' }
    view.rerender(<BlockRendererFrame renderer={other} source="two" />)
    const second = document.querySelector('iframe')!
    view.rerender(<BlockRendererFrame renderer={other} source="three" />)
    expect(second).not.toBe(first)
    expect(sourceOf(second)).toBe('two')
  })

  it('draws text that ends in half a character', () => {
    render(<BlockRendererFrame renderer={RENDERER} source={'a\uD83D'} />)
    expect(sourceOf(document.querySelector('iframe')!)).toBe('a\uFFFD')
  })
})

describe('BlockRendererFrame in the phone app', () => {
  const phoneWindow = window as unknown as Record<string, unknown>
  const bridge = phoneWindow.__CROWBAR__

  function onThePhone() {
    phoneWindow.__TAURI_INTERNALS__ = {}
    phoneWindow.__CROWBAR__ = { api: 'crowbar://localhost' }
  }

  function inThread(wsId: string) {
    return render(
      <LinkWorkspaceContext value={wsId}>
        <BlockRendererFrame renderer={RENDERER} source="raw" />
      </LinkWorkspaceContext>,
    )
  }

  function threadOnRemoteHost(known: boolean) {
    const paired = {
      id: 'host-1',
      name: 'host-1',
      endpoint: 'host-1.example:3737',
      pairedFingerprint: 'SHA256:aaaa',
      clientId: 'client-host-1',
    }
    useHostConfigStore.setState({ hosts: known ? [paired] : [], remoteEverPaired: true })
    seedProjects([
      { id: 'p1', name: 'p1', path: '/work/p1', lastActivity: new Date(0), hostId: 'host-1' },
    ])
    recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws-remote' })
  }

  afterEach(() => {
    delete phoneWindow.__TAURI_INTERNALS__
    phoneWindow.__CROWBAR__ = bridge
    useHostConfigStore.setState({ hosts: [], remoteEverPaired: false })
    resetEntities()
    useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
  })

  it('reads the bundle from the engine of a thread on this device', () => {
    onThePhone()
    inThread('ws-local')
    expect(document.querySelector('iframe')!.getAttribute('src')).toBe(
      'crowbar://localhost/v1/ext/draw/ui/ui/block.html#source=raw',
    )
  })

  it('reads the bundle from the engine of a thread on a paired host', () => {
    onThePhone()
    threadOnRemoteHost(true)
    inThread('ws-remote')
    expect(document.querySelector('iframe')!.getAttribute('src')).toBe(
      'crowbar://host-1/v1/ext/draw/ui/ui/block.html#source=raw',
    )
  })

  it('draws no frame while the host of the thread is unknown', () => {
    onThePhone()
    threadOnRemoteHost(false)
    inThread('ws-remote')
    expect(document.querySelector('iframe')).toBeNull()
  })
})
