import { useEffect, useState } from 'react'
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { DndScope } from '@/features/agent/chat/dock/dnd-scope'
import { Plate, PlateContent, usePlateEditor } from 'platejs/react'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/composer/plate/attachments/chat-markdown-asset-provider.test.tsx
import { MarkdownMessage } from '@/features/agent/transcript/plate/message/markdown-message'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { chatComposerPlugins } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
import { toast } from '@/features/window/stores/notice/toast-store'
import { useMarkdownAsset } from '@/features/editor/markdown/plate/asset/markdown-asset'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import { ChatMarkdownAssetProvider } from '@/features/agent/composer/plate/attachments/image/chat-markdown-asset-provider'
=======
import { MarkdownMessage } from '@/features/agent/transcript/plate/message/markdown-message'
import { MarkdownMessageStatic } from '@/features/agent/transcript/plate/message/markdown-message-static'
import { chatComposerPlugins } from '@/features/agent/composer/plate/editor/chat-composer-plugins'
import { toast } from '@/features/window/stores/notice/toast-store'
import { useMarkdownAsset } from '@/features/editor/markdown/plate/asset/markdown-asset'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
import { ChatMarkdownAssetProvider } from '@/features/agent/composer/plate/attachments/image/chat-markdown-asset-provider'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/composer/plate/attachments/image/chat-markdown-asset-provider.test.tsx
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/remote-host'
import { useWorkspaceScopeStore } from '@/lib/workspace/scope/workspace-scope-store'
import { installRemoteLoopbackNotice } from '@/features/hosts/lib/failure/remote-loopback-notice'

beforeEach(() => {
  resetHostWorld()
  installRemoteLoopbackNotice()
  useWorkspaceScopeStore.setState(useWorkspaceScopeStore.getInitialState())
  recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws1' })
})

function Probe() {
  const asset = useMarkdownAsset()
  const [resolved, setResolved] = useState<string | null | undefined>(undefined)
  useEffect(() => {
    if (asset && 'resolve' in asset)
      void asset.resolve('chats/c1/attachments/x.png').then(setResolved)
  }, [asset])
  return <span data-testid="probe">{resolved === undefined ? 'pending' : String(resolved)}</span>
}

describe('ChatMarkdownAssetProvider', () => {
  it('provides an asset whose resolve() fetches through the chat-attachment endpoint', async () => {
    const blob = new Blob(['x'], { type: 'image/png' })
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, blob: () => Promise.resolve(blob) })
    vi.stubGlobal('fetch', fetchMock)

    render(
      <ChatMarkdownAssetProvider wsId="ws1">
        <Probe />
      </ChatMarkdownAssetProvider>,
    )

    await waitFor(() =>
      expect(screen.getByTestId('probe').textContent).toMatch(/^data:image\/png;base64,/),
    )
    expect(fetchMock).toHaveBeenCalledWith(
      '/v1/spaces/p1/threads/c1/attachments/x.png',
      expect.anything(),
    )
    vi.unstubAllGlobals()
  })

  it('supplies wsId on the provided asset info', () => {
    const seen: ReturnType<typeof useMarkdownAsset>[] = []
    function CaptureWsId() {
      seen.push(useMarkdownAsset())
      return null
    }
    render(
      <ChatMarkdownAssetProvider wsId="ws1">
        <CaptureWsId />
      </ChatMarkdownAssetProvider>,
    )
    expect(seen[0]).toMatchObject({ wsId: 'ws1' })
  })

  it('makes the chat’s links its workspace’s: a remote loopback link is not opened here', () => {
    pairRemoteHost('h1', 'Build box')
    loadProjects(projectOn('p1', 'h1'))
    const open = vi.spyOn(window, 'open').mockReturnValue(null)
    const info = vi.spyOn(toast, 'info').mockReturnValue('')
    render(
      <ChatMarkdownAssetProvider wsId="ws1">
        <MarkdownMessageStatic>[preview](http://localhost:3000/)</MarkdownMessageStatic>
      </ChatMarkdownAssetProvider>,
    )

    fireEvent.click(screen.getByRole('link', { name: 'preview' }))

    expect(open).not.toHaveBeenCalled()
    expect(info.mock.calls[0]?.[0]).toMatch(/^This link is on Build box/)
    vi.restoreAllMocks()
  })

  it('memoizes the value across re-renders with the same wsId', () => {
    const seen: unknown[] = []
    function CaptureRef() {
      seen.push(useMarkdownAsset())
      return null
    }
    const { rerender } = render(
      <ChatMarkdownAssetProvider wsId="ws1">
        <CaptureRef />
      </ChatMarkdownAssetProvider>,
    )
    rerender(
      <ChatMarkdownAssetProvider wsId="ws1">
        <CaptureRef />
      </ChatMarkdownAssetProvider>,
    )
    expect(seen).toHaveLength(2)
    expect(seen[0]).toBe(seen[1])
  })

  it('produces a new value when wsId changes', () => {
    const seen: unknown[] = []
    function CaptureRef() {
      seen.push(useMarkdownAsset())
      return null
    }
    const { rerender } = render(
      <ChatMarkdownAssetProvider wsId="ws1">
        <CaptureRef />
      </ChatMarkdownAssetProvider>,
    )
    rerender(
      <ChatMarkdownAssetProvider wsId="ws2">
        <CaptureRef />
      </ChatMarkdownAssetProvider>,
    )
    expect(seen).toHaveLength(2)
    expect(seen[0]).not.toBe(seen[1])
  })

  it('hands out a new value when the workspace host resolves, and loads then, not before', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue({ ok: true, blob: () => Promise.resolve(new Blob(['x'])) })
    vi.stubGlobal('fetch', fetchMock)
    pairRemoteHost('host-1')

    render(
      <ChatMarkdownAssetProvider wsId="ws1">
        <Probe />
      </ChatMarkdownAssetProvider>,
    )
    await waitFor(() => expect(screen.getByTestId('probe').textContent).toBe('null'))
    expect(fetchMock).not.toHaveBeenCalled()

    act(() => loadProjects(projectOn('p1', 'local')))
    await waitFor(() => expect(screen.getByTestId('probe').textContent).toMatch(/^data:/))
    expect(fetchMock).toHaveBeenCalledTimes(1)
    vi.unstubAllGlobals()
  })
})

const DIAGRAM = '![a diagram](chats/c1/attachments/shot.png)'
const PNG_DATA_URL = /^data:image\/png;base64,/

const SURFACES = [
  {
    name: 'the static transcript render',
    draw: () => <MarkdownMessageStatic>{DIAGRAM}</MarkdownMessageStatic>,
  },
  {
    name: 'the interactive editor',
    draw: () => (
      <DndScope>
        <MarkdownMessage>{DIAGRAM}</MarkdownMessage>
      </DndScope>
    ),
  },
]

function stubImageFetch() {
  const blob = new Blob(['x'], { type: 'image/png' })
  const fetchMock = vi.fn().mockResolvedValue({ ok: true, blob: () => Promise.resolve(blob) })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

describe('image attachment resolution', () => {
  it.each(SURFACES)('resolves ![alt](ref) to fetched bytes in $name', async ({ draw }) => {
    const fetchMock = stubImageFetch()
    render(<ChatMarkdownAssetProvider wsId="ws1">{draw()}</ChatMarkdownAssetProvider>)
    const img = await screen.findByRole('img', { name: 'a diagram' })
    await waitFor(() => expect(img.getAttribute('src')).toMatch(PNG_DATA_URL))
    expect(fetchMock).toHaveBeenCalledWith(
      expect.stringContaining('/threads/c1/attachments/shot.png'),
      expect.anything(),
    )
    vi.unstubAllGlobals()
  })

  it('leaves the raw src alone with no MarkdownAssetContext', () => {
    render(<MarkdownMessageStatic>{DIAGRAM}</MarkdownMessageStatic>)
    expect(screen.getByRole('img', { name: 'a diagram' }).getAttribute('src')).toBe(
      'chats/c1/attachments/shot.png',
    )
  })
})

const TWO_ATTACHMENTS = [
  {
    type: 'p',
    children: [{ type: 'a', url: 'chats/c1/attachments/a.pdf', children: [{ text: 'a.pdf' }] }],
  },
  {
    type: 'img',
    url: 'chats/c1/attachments/b.png',
    caption: [{ text: 'b.png' }],
    children: [{ text: '' }],
  },
]

function ComposerLike({ n }: { n: number }) {
  const editor = usePlateEditor({
    plugins: chatComposerPlugins,
    value: [...TWO_ATTACHMENTS, { type: 'p', children: [{ text: `draft ${n}` }] }],
  })
  return (
    <Plate editor={editor}>
      <PlateContent />
    </Plate>
  )
}

function RerenderHarness() {
  const [n, setN] = useState(0)
  return (
    <DndScope>
      <ChatMarkdownAssetProvider wsId="ws1">
        <ComposerLike n={n} />
      </ChatMarkdownAssetProvider>
      <button onClick={() => setN((v) => v + 1)}>rerender</button>
    </DndScope>
  )
}

const SENT_MARKDOWN = '[a.pdf](chats/c1/attachments/a.pdf)\n\n![b.png](chats/c1/attachments/b.png)'

function SubmitHarness() {
  const [seed, setSeed] = useState<number | null>(0)
  return (
    <DndScope>
      <ChatMarkdownAssetProvider wsId="ws1">
        {seed === null ? (
          <MarkdownMessage>{SENT_MARKDOWN}</MarkdownMessage>
        ) : (
          <ComposerLike key={seed} n={seed} />
        )}
      </ChatMarkdownAssetProvider>
      <button onClick={() => setSeed(null)}>submit</button>
    </DndScope>
  )
}

describe('a plain attachment pair in the composer', () => {
  it('survives 60 unrelated re-renders with no runaway update-depth error', () => {
    stubImageFetch()
    render(<RerenderHarness />)
    for (let i = 0; i < 60; i++) act(() => screen.getByText('rerender').click())
    expect(screen.getByRole('link', { name: /a\.pdf/ })).toBeInTheDocument()
    vi.unstubAllGlobals()
  })

  it('survives the composer unmounting as the transcript mounts the same attachments', () => {
    stubImageFetch()
    render(<SubmitHarness />)
    act(() => screen.getByText('submit').click())
    expect(screen.getByRole('link', { name: /a\.pdf/ })).toBeInTheDocument()
    vi.unstubAllGlobals()
  })
})
