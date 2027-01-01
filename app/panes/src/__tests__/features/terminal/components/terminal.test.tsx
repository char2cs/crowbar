import { knowThread, resetKnownThreads } from '@/__tests__/__fixtures__/workspace/known-threads'
import { act, render, screen, waitFor } from '@testing-library/react'
import { createElement, createRef } from 'react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

const bridge = vi.hoisted(() => ({
  opened: [] as Array<{ sessionId: string; base: string }>,
  live: [] as string[],
  unreachable: false,
  hung: false,
  written: [] as string[],
}))

function openTerminal(sessionId: string, base: string) {
  bridge.opened.push({ sessionId, base })
  const write = vi.fn((data: string) => bridge.written.push(data))
  const idle = () => () => {}
  return {
    sessionId,
    alive: true,
    close: vi.fn(),
    onDrop: idle,
    listen: idle,
    setTheme: vi.fn(),
    resize: vi.fn(),
    write,
  }
}

async function terminalListLive(): Promise<string[]> {
  if (bridge.hung) return new Promise<string[]>(() => {})
  if (bridge.unreachable) throw new Error('cannot reach the host')
  return [...bridge.live]
}

vi.mock('@/lib/terminal/terminal-sessions', () => ({
  openTerminal,
  terminalListLive,
  terminalCreate: async () => 'fresh',
}))

import { XtermTerminal } from '@/features/terminal/components/terminal'
import type { TerminalFocusHandle } from '@/features/terminal/components/connection/terminal-focus-handle'
import { useTerminalStore } from '@/features/terminal/stores/terminal-store'
import * as platform from '@/lib/shell/platform'
import { useDeviceTraits } from '@/lib/shell/device-traits'
import { hostDotLabel } from '@/features/hosts/lib/probe/host-tone'
import { getOrCreateHostRuntime } from '@/features/hosts/host-runtime-registry'
import { reportChannelClosed, useConnectionStore } from '@/lib/ws/connection/connection-store'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'

beforeEach(() => {
  bridge.opened.length = 0
  bridge.live = []
  bridge.unreachable = false
  bridge.hung = false
  bridge.written = []
  vi.restoreAllMocks()
  useDeviceTraits.setState({ traits: [] })
  localStorage.clear()
  useTerminalStore.setState({ sessions: new Map() })
  resetKnownThreads()
  resetHostWorld()
})

async function mount(props: Record<string, unknown>) {
  let result!: ReturnType<typeof render>
  await act(async () => {
    result = render(
      createElement(XtermTerminal, { sessionId: 'tab-1', isActive: true, ...props } as never),
    )
  })
  return result
}

describe('XtermTerminal', () => {
  it("waits for its workspace's owning chat before attaching, then attaches under it", async () => {
    await mount({ workspaceId: 'ws-2' })
    expect(bridge.opened).toHaveLength(0)

    await act(async () => {
      knowThread({ projectId: 'p', repoId: 'r', wsId: 'ws-2' })
    })
    expect(bridge.opened).toEqual([{ sessionId: 'fresh', base: '/v1/threads/ws-2/terminals' }])
  })

  it('a never-shown tab attaches nothing until it is first shown', async () => {
    knowThread({ projectId: 'p', repoId: 'r', wsId: 'ws-1' })
    const { rerender } = await mount({ workspaceId: 'ws-1', isVisible: false })
    expect(bridge.opened).toHaveLength(0)
    const shown = { sessionId: 'tab-1', isActive: true, workspaceId: 'ws-1', isVisible: true }
    await act(async () => rerender(createElement(XtermTerminal, shown)))
    expect(bridge.opened).toHaveLength(1)
  })

  it.each([
    ['a shell tab', { workspaceId: 'ws-1' }, 'tab-1', 'onTerminalExit', 'onSessionGone'],
    [
      'an agent view',
      { sessionId: 'agent-pty', workspaceId: 'ws-1', chatId: 'chat-9', attachOnly: true },
      'agent-pty',
      'onSessionGone',
      'onTerminalExit',
    ],
  ])("routes %s's ended session to %s", async (_case, props, id, routed, ignored) => {
    knowThread({ projectId: 'p', repoId: 'r', wsId: 'ws-1' })
    useTerminalStore.getState().updateSession('tab-1', { connectionId: 'pty-gone' })
    const callbacks = { onTerminalExit: vi.fn(), onSessionGone: vi.fn() }
    await mount({ ...props, ...callbacks })
    expect(callbacks[routed as keyof typeof callbacks]).toHaveBeenCalledExactlyOnceWith(id)
    expect(callbacks[ignored as keyof typeof callbacks]).not.toHaveBeenCalled()
  })

  it('hands its owner a focus handle, and takes it back on unmount', async () => {
    const ref = createRef<TerminalFocusHandle>()
    const { unmount } = await mount({
      sessionId: 'agent-pty',
      workspaceId: 'ws-1',
      chatId: 'chat-9',
      attachOnly: true,
      ref,
    })
    expect(ref.current?.focus).toBeTypeOf('function')
    unmount()
    expect(ref.current).toBeNull()
  })

  it('hands its owner a handle that sends input to the session', async () => {
    knowThread({ projectId: 'p', repoId: 'r', wsId: 'ws-1' })
    const ref = createRef<TerminalFocusHandle>()
    await mount({ workspaceId: 'ws-1', ref })
    await act(async () => ref.current?.send('\x1b[A'))
    expect(bridge.written).toEqual(['\x1b[A'])
  })

  it.each([
    ['takes the keyboard', ['hardwareKeyboard'] as const, true],
    ['leaves the keys on the screen away', [] as const, false],
  ])('on a phone it %s when shown', async (_case, traits, isTyped) => {
    vi.spyOn(platform, 'isPhone').mockReturnValue(true)
    useDeviceTraits.setState({ traits: [...traits] })
    const room = new DOMRect(0, 0, 800, 600)
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue(room)
    knowThread({ projectId: 'p', repoId: 'r', wsId: 'ws-1' })
    const { container } = await mount({ workspaceId: 'ws-1' })
    await waitFor(() => expect(container.querySelector('.xterm')).not.toBeNull())
    await act(async () => {})
    expect(container.contains(document.activeElement)).toBe(isTyped)
  })

  describe('while its host is not there', () => {
    function remoteWorkspace(status: 'up' | 'down' | 'needs-repair') {
      pairRemoteHost('h1', 'Build box')
      loadProjects(projectOn('p', 'h1'))
      knowThread({ projectId: 'p', repoId: 'r', wsId: 'ws-r' })
      getOrCreateHostRuntime('h1').getState().setStatus(status)
      useTerminalStore.getState().updateSession('tab-1', { connectionId: 'pty-1' })
      bridge.unreachable = true
    }

    it('names the host that is down, and goes once the terminal attaches', async () => {
      remoteWorkspace('down')
      await mount({ workspaceId: 'ws-r' })

      expect(screen.getByRole('status').textContent).toBe(
        `Build box is not available right now${hostDotLabel('down')}`,
      )
      bridge.unreachable = false
      bridge.live = ['pty-1']
      await act(async () => getOrCreateHostRuntime('h1').getState().setStatus('up'))
      expect(bridge.opened).toEqual([
        { sessionId: 'pty-1', base: 'crowbar://h1/v1/threads/ws-r/terminals' },
      ])
      expect(screen.queryByRole('status')).toBeNull()
    })

    it('says nothing over a terminal still attached when a probe finds its host down', async () => {
      remoteWorkspace('down')
      bridge.unreachable = false
      bridge.live = ['pty-1']
      getOrCreateHostRuntime('h1').getState().setStatus('up')
      await mount({ workspaceId: 'ws-r' })
      expect(bridge.opened).toHaveLength(1)

      await act(async () => getOrCreateHostRuntime('h1').getState().setStatus('down'))
      expect(screen.queryByRole('status')).toBeNull()
    })

    it('says a host needing repair is not available, and why', async () => {
      remoteWorkspace('needs-repair')
      await mount({ workspaceId: 'ws-r' })
      expect(screen.getByRole('status').textContent).toBe(
        `Build box is not available right now${hostDotLabel('needs-repair')}`,
      )
    })

    it('says nothing while a terminal on an up host is attaching', async () => {
      remoteWorkspace('up')
      bridge.unreachable = false
      bridge.hung = true
      await mount({ workspaceId: 'ws-r' })

      expect(bridge.opened).toHaveLength(0)
      expect(screen.queryByRole('status')).toBeNull()
    })

    it('says a host with no live stream cannot attach this terminal', async () => {
      remoteWorkspace('up')
      reportChannelClosed('crowbar://h1/v1/projects', 'h1')
      try {
        await mount({ workspaceId: 'ws-r' })

        expect(screen.getByRole('status').textContent).toBe(
          'Build box: no live stream — this terminal can’t attach',
        )
      } finally {
        useConnectionStore.setState(useConnectionStore.getInitialState())
      }
    })

    it('says it waits while the workspace’s host is not known yet', async () => {
      pairRemoteHost('h1', 'Build box')
      knowThread({ projectId: 'p', repoId: 'r', wsId: 'ws-r' })
      await mount({ workspaceId: 'ws-r' })
      expect(screen.getByRole('status').textContent).toBe('Waiting for this terminal’s host…')
      expect(bridge.opened).toHaveLength(0)
    })

    it('says nothing for a Local terminal, attached or not', async () => {
      await mount({ workspaceId: 'ws-2' })
      expect(bridge.opened).toHaveLength(0)
      expect(screen.queryByRole('status')).toBeNull()
    })
  })
})
