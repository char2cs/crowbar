import type { TerminalConnection } from '@/lib/terminal/terminal-connection'
import type { TerminalFrame } from '@/lib/terminal/terminal-frame'
import type { Terminal as XtermTerminal } from '@xterm/xterm'
import { useCallback, useEffect, useRef, type RefObject } from 'react'
import { markStart, markEnd } from '@/lib/perf/instrumentation'
import { themeRegistry } from '@/extensions/theme-registry'
import { sanitizeTerminalTitle } from '@/features/terminal/lib/session/terminal-title'
import { shouldScrollScrollback } from '@/features/terminal/lib/xterm/wheel-routing'
import { recordInputTape } from '@/features/terminal/lib/tape/input-tape'
import { readTerminalThemePayload } from '../xterm/use-terminal-theme'

const RIS = new Uint8Array([0x1b, 0x63])
const FOCUS_IN = '\x1b[I'
const FOCUS_OUT = '\x1b[O'
const WHEEL_LINE_PIXELS = 40
const WHEEL_LINES_PER_NOTCH = 3

type Write = (data: string, origin?: string) => void
type Unbind = () => void
type TerminalTheme = NonNullable<XtermTerminal['options']['theme']>

function withReset(data: Uint8Array): Uint8Array {
  const chunk = new Uint8Array(RIS.length + data.length)
  chunk.set(RIS)
  chunk.set(data, RIS.length)
  return chunk
}

function revealEnd(terminal: XtermTerminal): void {
  terminal.scrollToBottom()
  terminal.refresh(0, terminal.rows - 1)
}

interface UseTerminalConnectionOptions {
  connection: TerminalConnection | null
  created: boolean
  getTerminalTheme: () => TerminalTheme
  initialCommand?: string
  onTerminalExit?: (sessionId: string) => void
  sessionId: string
  terminal: XtermTerminal | null
  updateSession: (sessionId: string, updates: { title?: string }) => void
}

interface PendingCommand {
  text: string
  onSent: () => void
}

interface CommandSource {
  initialCommand: string | undefined
  created: boolean
  sentTo: RefObject<TerminalConnection | null>
  connection: TerminalConnection
}

function pendingCommand({
  initialCommand,
  created,
  sentTo,
  connection,
}: CommandSource): PendingCommand | null {
  const due = Boolean(initialCommand) && created && sentTo.current !== connection
  if (!due) return null
  return { text: `${initialCommand}\n`, onSent: () => void (sentTo.current = connection) }
}

class FramePump {
  private finalizePending = true

  constructor(
    private readonly terminal: XtermTerminal,
    private readonly connection: TerminalConnection,
    private command: PendingCommand | null,
    private readonly onExit: () => void,
  ) {}

  readonly handle = (frame: TerminalFrame): void => {
    if (frame.exit) return this.onExit()
    this.sendInitialCommand()
    if (!frame.snapshot) return this.writeFrame(frame.data)
    this.finalizePending = false
    this.terminal.write(withReset(frame.data), () => revealEnd(this.terminal))
  }

  private sendInitialCommand(): void {
    const command = this.command
    if (!command) return
    this.command = null
    command.onSent()
    this.connection.write(command.text)
  }

  private writeFrame(data: Uint8Array): void {
    const finalize = this.finalizePending
    this.finalizePending = false
    const { terminal } = this
    terminal.write(data, () => {
      markEnd('terminal.echo')
      if (finalize) revealEnd(terminal)
    })
  }
}

function bindInput(terminal: XtermTerminal, write: Write, report: (title: string) => void): Unbind {
  const disposables = [
    terminal.onData((data) => {
      if (data === FOCUS_IN || data === FOCUS_OUT) return
      markStart('terminal.echo')
      write(data, 'onData')
    }),
    terminal.onTitleChange((rawTitle) => report(sanitizeTerminalTitle(rawTitle))),
  ]
  return () => disposables.forEach((disposable) => disposable.dispose())
}

function bindTheme(
  terminal: XtermTerminal,
  connection: TerminalConnection,
  getTerminalTheme: () => TerminalTheme,
): Unbind {
  connection.setTheme(readTerminalThemePayload())
  return themeRegistry.onThemeChange(() => {
    terminal.options.theme = getTerminalTheme()
    connection.setTheme(readTerminalThemePayload())
  })
}

function wheelLines(event: WheelEvent): number {
  const notches = Math.ceil(Math.abs(event.deltaY) / WHEEL_LINE_PIXELS)
  return notches * (event.deltaY < 0 ? -1 : 1) * WHEEL_LINES_PER_NOTCH
}

function bindWheel(terminal: XtermTerminal): Unbind {
  const container = terminal.element?.parentElement
  const handleWheel = (event: WheelEvent) => {
    const mode = terminal.modes?.mouseTrackingMode
    if (!shouldScrollScrollback(event, mode, terminal.buffer.active.type)) return
    event.preventDefault()
    event.stopPropagation()
    terminal.scrollLines(wheelLines(event))
  }
  container?.addEventListener('wheel', handleWheel, { capture: true, passive: false })
  return () => container?.removeEventListener('wheel', handleWheel, true)
}

function bindFocusReports(terminal: XtermTerminal, write: Write): Unbind {
  const report = (sequence: string) => {
    if (terminal.modes?.sendFocusMode) write(sequence, 'focus-report')
  }
  const onFocus = () => report(FOCUS_IN)
  const onBlur = () => report(FOCUS_OUT)
  window.addEventListener('focus', onFocus)
  window.addEventListener('blur', onBlur)
  return () => {
    window.removeEventListener('focus', onFocus)
    window.removeEventListener('blur', onBlur)
  }
}

function flushPending(connection: TerminalConnection | null, pending: RefObject<string>): void {
  if (!connection?.alive || !pending.current) return
  connection.write(pending.current)
  pending.current = ''
}

function releaseAll(unbinds: Unbind[], unlisten: Unbind) {
  unbinds.reverse().forEach((unbind) => unbind())
  unlisten()
}

interface Attached {
  terminal: XtermTerminal
  connection: TerminalConnection
  command: PendingCommand | null
}

interface Wiring {
  write: Write
  getTerminalTheme: () => TerminalTheme
  sessionId: string
  onTerminalExitRef: RefObject<((sessionId: string) => void) | undefined>
  updateSession: UseTerminalConnectionOptions['updateSession']
}

function attachTerminal({ terminal, connection, command }: Attached, wiring: Wiring): Unbind {
  const { write, sessionId } = wiring
  const pump = new FramePump(terminal, connection, command, () =>
    wiring.onTerminalExitRef.current?.(sessionId),
  )
  const unlisten = connection.listen((frame) => pump.handle(frame))
  const unbinds = [
    bindInput(terminal, write, (title) => wiring.updateSession(sessionId, { title })),
    bindTheme(terminal, connection, wiring.getTerminalTheme),
    bindWheel(terminal),
    bindFocusReports(terminal, write),
  ]
  return () => releaseAll(unbinds, unlisten)
}

function useConnectionWrite(connection: TerminalConnection | null) {
  const connectionRef = useRef(connection)
  const pendingInputRef = useRef('')

  const write = useCallback((data: string, origin = 'unknown') => {
    if (!data) return
    recordInputTape('write', origin, data)
    const conn = connectionRef.current
    if (conn?.alive) return conn.write(data)
    pendingInputRef.current += data
  }, [])

  useEffect(() => {
    connectionRef.current = connection
    flushPending(connection, pendingInputRef)
  }, [connection])

  return write
}

function useLatestExit(onTerminalExit: ((sessionId: string) => void) | undefined) {
  const ref = useRef(onTerminalExit)
  useEffect(() => {
    ref.current = onTerminalExit
  }, [onTerminalExit])
  return ref
}

export function useTerminalConnection({
  connection,
  created,
  getTerminalTheme,
  initialCommand,
  onTerminalExit,
  sessionId,
  terminal,
  updateSession,
}: UseTerminalConnectionOptions) {
  const onTerminalExitRef = useLatestExit(onTerminalExit)
  const initialCommandSentToRef = useRef<TerminalConnection | null>(null)
  const write = useConnectionWrite(connection)

  useEffect(() => {
    if (!terminal || !connection) return
    const sentTo = initialCommandSentToRef
    const command = pendingCommand({ initialCommand, created, sentTo, connection })
    const wiring = { write, getTerminalTheme, sessionId, onTerminalExitRef, updateSession }
    return attachTerminal({ terminal, connection, command }, wiring)
  }, [
    connection,
    created,
    getTerminalTheme,
    initialCommand,
    onTerminalExitRef,
    sessionId,
    terminal,
    updateSession,
    write,
  ])

  return { write }
}
