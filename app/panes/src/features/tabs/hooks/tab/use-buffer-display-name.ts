import { useCallback, useMemo } from 'react'
import { useShallow } from 'zustand/react/shallow'
import { useTerminalStore } from '@/features/terminal/stores/terminal-store'
import type { Terminal } from '@/features/terminal/stores/terminal'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import { calculateDisplayNames } from '../../lib/path-shortener'

interface UseBufferDisplayNameOptions {
  buffers: PaneContent[]
}

const FIELD_SEP = ''
const TERMINAL = 'terminal'
const DEFAULT_TERMINAL_TITLE = 'Default Terminal'
const MAX_TITLE_LENGTH = 28
const LAST_C0_CONTROL = 31
const OTHER_CONTROLS = [127, 155]
const NOT_IN_TITLE = /[@/\\]/

interface TerminalSessionFields {
  customName: boolean
  name: string
  title: string
  currentDirectory: string
}

type TerminalContent = Extract<PaneContent, { type: typeof TERMINAL }>

const isTerminal = (buffer: PaneContent): buffer is TerminalContent => buffer.type === TERMINAL

const isControlCode = (code: number) => code <= LAST_C0_CONTROL || OTHER_CONTROLS.includes(code)

function isUsefulTerminalTitle(title: string): boolean {
  if (!title || title === DEFAULT_TERMINAL_TITLE) return false
  if (title.length > MAX_TITLE_LENGTH || NOT_IN_TITLE.test(title)) return false
  return ![...title].some((char) => isControlCode(char.charCodeAt(0)))
}

function directoryLabel(directory?: string): string {
  if (!directory) return ''
  const normalized = directory.replace(/[\\/]+$/, '')
  return normalized.split(/[\\/]/).pop() || directory
}

function commandLabel(command?: string): string {
  if (!command) return ''
  const firstSegment = command.trim().split(/\s+/)[0]
  return firstSegment?.split(/[\\/]/).pop() || ''
}

function sessionFieldTuple(
  buffer: TerminalContent,
  session: Partial<Terminal> | undefined,
): string {
  return [
    buffer.sessionId,
    session?.customName ? '1' : '0',
    session?.name ?? '',
    session?.title ?? '',
    session?.currentDirectory ?? '',
  ].join(FIELD_SEP)
}

function parseSessionFields(tuples: string[]): Map<string, TerminalSessionFields> {
  const entries = tuples.map((tuple): [string, TerminalSessionFields] => {
    const [sessionId, customName, name, title, currentDirectory] = tuple.split(FIELD_SEP)
    return [sessionId, { customName: customName === '1', name, title, currentDirectory }]
  })
  return new Map(entries)
}

function terminalName(
  buffer: TerminalContent,
  session: TerminalSessionFields | undefined,
): string | undefined {
  if (session?.customName) return session.name?.trim() || buffer.name
  const title = session?.title?.trim()
  if (title && isUsefulTerminalTitle(title)) return title
  const command = commandLabel(buffer.initialCommand)
  if (command) return command
  return directoryLabel(session?.currentDirectory || buffer.workingDirectory) || undefined
}

export function useBufferDisplayName({ buffers }: UseBufferDisplayNameOptions) {
  const sessionFieldTuples = useTerminalStore(
    useShallow((state) =>
      buffers.flatMap((buffer) =>
        isTerminal(buffer) ? [sessionFieldTuple(buffer, state.sessions.get(buffer.sessionId))] : [],
      ),
    ),
  )
  const terminalSessionFields = useMemo(
    () => parseSessionFields(sessionFieldTuples),
    [sessionFieldTuples],
  )
  const displayNames = useMemo(() => calculateDisplayNames(buffers), [buffers])

  return useCallback(
    (buffer: PaneContent) => {
      const terminal = isTerminal(buffer)
        ? terminalName(buffer, terminalSessionFields.get(buffer.sessionId))
        : undefined
      return terminal ?? displayNames.get(buffer.id) ?? buffer.name
    },
    [displayNames, terminalSessionFields],
  )
}
