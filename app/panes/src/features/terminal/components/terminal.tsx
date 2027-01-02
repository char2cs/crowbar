import { useKeyListed } from '@/lib/host/host-resolve'
import { hasKeys } from '@/lib/interaction/has-keys'
import React, {
  useCallback,
  useEffect,
  useImperativeHandle,
  useRef,
  useState,
  type Ref,
} from 'react'
import type { Terminal } from '@xterm/xterm'
import { useTerminalAttachment } from '../hooks/attachment/use-terminal-attachment'
import { useTerminalConnection } from '../hooks/attachment/use-terminal-connection'
import { useTerminalFileDrop } from '../hooks/attachment/use-terminal-file-drop'
import { usePtySizeSync, fitToContainer } from '../hooks/use-pty-size-sync'
import { useTerminalSearch } from '../hooks/search/use-terminal-search'
import { useTerminalShortcuts } from '../hooks/use-terminal-shortcuts'
import { useTerminalTheme } from '../hooks/use-terminal-theme'
import { useXtermInstance } from '../hooks/use-xterm-instance'
import type { TerminalAddons } from '../hooks/addon/terminal-addons'
import type { TerminalSearchState } from '../hooks/search/terminal-search-state'
import { useTerminalStore } from '../stores/terminal-store'
import { forgetTyped } from '../lib/input/phone-typing'
import { TerminalHostNotice } from './terminal-host-notice'
import type { TerminalFocusHandle } from './connection/terminal-focus-handle'
import { TerminalSearch } from './search/terminal-search'
import '@xterm/xterm/css/xterm.css'
import './terminal.css'

interface XtermTerminalProps {
  sessionId: string
  workspaceId: string
  chatId?: string
  paneId?: string
  isActive: boolean
  isVisible?: boolean
  ref?: Ref<TerminalFocusHandle>
  onTerminalExit?: (sessionId: string) => void
  initialCommand?: string
  workingDirectory?: string
  attachOnly?: boolean
  onSessionGone?: (goneSessionId: string) => void
  flush?: boolean
}

interface SessionInputs extends Omit<
  XtermTerminalProps,
  'ref' | 'isActive' | 'flush' | 'isVisible' | 'attachOnly'
> {
  activated: boolean
  isVisible: boolean
  attachOnly: boolean
}

function useActivated({ isVisible }: { isVisible: boolean }): boolean {
  const [activated, setActivated] = useState(isVisible)
  if (isVisible && !activated) setActivated(true)
  return activated
}

function useWorkingDirectory(sessionId: string, workingDirectory: string | undefined): void {
  const updateSession = useTerminalStore((s) => s.updateSession)
  useEffect(() => {
    if (workingDirectory) updateSession(sessionId, { currentDirectory: workingDirectory })
  }, [sessionId, updateSession, workingDirectory])
}

function useSessionEnded({ attachOnly, onSessionGone, onTerminalExit }: SessionInputs) {
  const onSessionGoneRef = useRef(onSessionGone)
  const onTerminalExitRef = useRef(onTerminalExit)
  useEffect(() => {
    onSessionGoneRef.current = onSessionGone
    onTerminalExitRef.current = onTerminalExit
  }, [onSessionGone, onTerminalExit])
  return useCallback(
    (endedSessionId: string) => {
      if (!attachOnly) return onTerminalExitRef.current?.(endedSessionId)
      onSessionGoneRef.current?.(endedSessionId)
    },
    [attachOnly],
  )
}

function useAttached(inputs: SessionInputs) {
  const { sessionId, workspaceId, chatId, attachOnly, activated } = inputs
  const listed = useKeyListed(workspaceId)
  const chatScopeReady = Boolean(chatId) || listed
  useWorkingDirectory(sessionId, inputs.workingDirectory)
  const onEnded = useSessionEnded(inputs)
  const enabled = activated && chatScopeReady
  const { connection, created } = useTerminalAttachment({
    sessionId,
    workspaceId,
    chatId,
    attachOnly,
    enabled,
    onEnded,
  })
  return { connection, created, onEnded }
}

function useXtermSession(inputs: SessionInputs, container: HTMLDivElement | null) {
  const { sessionId, workspaceId, paneId, activated, isVisible, initialCommand } = inputs
  const updateSession = useTerminalStore((s) => s.updateSession)
  const { getTerminalTheme } = useTerminalTheme()
  const { connection, created, onEnded } = useAttached(inputs)
  const writeRef = useRef<(data: string, origin: string) => void>(() => {})
  const write = useCallback((data: string, origin: string) => writeRef.current(data, origin), [])
  const { terminal, addons } = useXtermInstance({
    sessionId,
    workspaceId,
    paneId,
    container,
    enabled: activated,
    write,
  })
  const connectionIo = useTerminalConnection({
    connection,
    created,
    getTerminalTheme,
    initialCommand,
    onTerminalExit: onEnded,
    sessionId,
    terminal,
    updateSession,
  })
  useEffect(() => {
    writeRef.current = connectionIo.write
  }, [connectionIo.write])
  const fitAddon = addons?.fitAddon ?? null
  usePtySizeSync({ terminal, fitAddon, container, connection, isVisible })
  return { connection, terminal, addons, write: connectionIo.write }
}

interface HandleSources {
  ref: Ref<TerminalFocusHandle> | undefined
  sessionId: string
  terminal: Terminal | null
  addons: TerminalAddons | null
  container: HTMLDivElement | null
  search: TerminalSearchState
  write: (data: string, origin: string) => void
  focus: () => void
}

function sendKey(terminal: Terminal | null, write: HandleSources['write'], data: string): void {
  if (terminal?.textarea) forgetTyped(terminal.textarea)
  write(data, 'key-bar')
}

function useTerminalHandles(sources: HandleSources): void {
  const { ref, sessionId, terminal, addons, container, search, write, focus } = sources
  const getSession = useTerminalStore((s) => s.getSession)
  const refit = useCallback(() => {
    fitToContainer(addons?.fitAddon ?? null, container)
  }, [addons, container])

  useImperativeHandle(
    ref,
    () => ({ focus, send: (data: string) => sendKey(terminal, write, data) }),
    [focus, terminal, write],
  )
  useImperativeHandle(
    getSession(sessionId)?.ref,
    () => ({
      terminal,
      searchAddon: addons?.searchAddon,
      focus: () => terminal?.focus(),
      showSearch: search.open,
      blur: () => terminal?.blur(),
      clear: () => terminal?.clear(),
      selectAll: () => terminal?.selectAll(),
      clearSelection: () => terminal?.clearSelection(),
      getSelection: () => terminal?.getSelection() || '',
      paste: (text: string) => terminal?.paste(text),
      scrollToTop: () => terminal?.scrollToTop(),
      scrollToBottom: () => terminal?.scrollToBottom(),
      findNext: (term: string) => addons?.searchAddon.findNext(term),
      findPrevious: (term: string) => addons?.searchAddon.findPrevious(term),
      serialize: () => (terminal ? addons?.serializeAddon.serialize() : ''),
      resize: refit,
    }),
    [addons, refit, search.open, terminal],
  )
}

interface FocusOnActivate {
  shouldFocus: boolean
  terminal: Terminal | null
}

function useFocusOnActivate({ shouldFocus, terminal }: FocusOnActivate): void {
  useEffect(() => {
    const canFocus = shouldFocus && hasKeys()
    if (canFocus && terminal) terminal.focus()
  }, [shouldFocus, terminal])
}

function useFocusOnMouseDown(container: HTMLElement | null, focus: () => void): void {
  useEffect(() => {
    if (!container) return
    container.addEventListener('mousedown', focus)
    return () => container.removeEventListener('mousedown', focus)
  }, [container, focus])
}

function useMountPoint() {
  const [container, setContainer] = useState<HTMLDivElement | null>(null)
  const containerRef = useRef<HTMLDivElement | null>(null)
  const attachContainer = useCallback((node: HTMLDivElement | null) => {
    containerRef.current = node
    setContainer(node)
  }, [])
  return { container, containerRef, attachContainer }
}

export const XtermTerminal: React.FC<XtermTerminalProps> = (props) => {
  const { sessionId, workspaceId, isActive, ref, flush = false } = props
  const { isVisible = true, attachOnly = false } = props
  const { container, containerRef, attachContainer } = useMountPoint()
  const activated = useActivated({ isVisible })
  const inputs = { ...props, activated, isVisible, attachOnly }
  const { connection, terminal, addons, write } = useXtermSession(inputs, container)
  const focusTerminal = useCallback(() => terminal?.focus(), [terminal])
  useTerminalFileDrop(containerRef, write, focusTerminal)
  const search = useTerminalSearch(terminal, addons)
  useTerminalShortcuts({ isActive, container, search })
  const handles = { ref, sessionId, terminal, addons, container, search, write }
  useTerminalHandles({ ...handles, focus: focusTerminal })
  useFocusOnActivate({ shouldFocus: isActive && isVisible, terminal })
  useFocusOnMouseDown(container, focusTerminal)

  return (
    <div className="relative flex h-full w-full flex-col overflow-hidden bg-transparent">
      <TerminalSearch {...search.barProps} />
      {connection === null && <TerminalHostNotice wsId={workspaceId} />}
      <div className={`flex min-h-0 flex-1 flex-col ${flush ? '' : 'pl-[16px]'}`}>
        <div
          ref={attachContainer}
          id={`terminal-${sessionId}`}
          data-terminal-drop-target
          data-selectable
          data-terminal-session-id={sessionId}
          className="xterm-container flex h-full min-h-0 flex-1 text-foreground"
        />
      </div>
    </div>
  )
}
