import { useCallback, useState } from 'react'
import type { Dispatch, MouseEvent, SetStateAction } from 'react'
import { switchProvider } from '@/features/agent/api/chat/agent-chat-commands'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { AgentChatPaneBodyProps } from '@/features/agent/pane/agent-chat-pane-body-props'
import { IDLE, REVIVING, TERMINAL_VIEW, ATTACHED } from '@/features/agent/pane/state/pane-views'
import type { PaneState } from '@/features/agent/pane/state/pane-state'
import { useTerminalEscort } from '@/features/agent/terminal/use-terminal-escort'
import { useWindowChord } from '@/features/agent/pane/frame/use-window-chord'
import { toastSpawnFailure } from '@/features/agent/lib/chat/spawn-error'
import {
  effectiveSelection,
  stageSelection as stageSelectionFrom,
  type StagedSelection,
} from '@/features/agent/lib/selection/staged-selection'
import { useEffectiveChordMap } from '@/features/keymaps/use-effective-keymap'
import { AGENT_CYCLE_PROVIDER } from '@/features/keymaps/lib/registry'

type Escort = ReturnType<typeof useTerminalEscort>

function useStagedChoice({ activeProviderId, chatModel, chatEffort }: PaneState['fields']) {
  const [staged, setStaged] = useState<StagedSelection | null>(null)
  const live = { providerId: activeProviderId, model: chatModel, effort: chatEffort }
  const stageSelection = useCallback(
    (providerId: string, model: string, effort: string) => {
      const current = { providerId: activeProviderId, model: chatModel, effort: chatEffort }
      setStaged(stageSelectionFrom(current, { providerId, model, effort }))
    },
    [activeProviderId, chatModel, chatEffort],
  )
  return { effective: effectiveSelection(staged, live), stageSelection }
}

function escortOptions(props: AgentChatPaneBodyProps, state: PaneState) {
  const { view, fields, attach, refs } = state
  return {
    wsId: props.wsId,
    chatId: state.shownChatId,
    providers: state.providers,
    activeProviderId: fields.activeProviderId,
    onTerminalSurface: fields.onTerminalSurface,
    recordedSurface: state.recordedSurface,
    waiting: state.waiting,
    isVisible: props.isVisible,
    presentation: view.presentation,
    setPresentation: view.setPresentation,
    splitting: view.splitting,
    setSplitFocus: view.setSplitFocus,
    setReturnOffered: view.setReturnOffered,
    terminalApiRef: refs.terminalApi,
    dormant: attach.attachment.state === IDLE,
    offline: attach.offline,
    startSession: attach.startSession,
  }
}

function nextProvider(providers: AgentProvider[], activeId: string): AgentProvider | undefined {
  const enabled = providers.filter((p) => p.enabled)
  if (enabled.length < 2) return undefined
  const i = enabled.findIndex((p) => p.id === activeId)
  const next = enabled[(i + 1) % enabled.length]
  return next && next.id !== activeId ? next : undefined
}

async function attemptSwitch(
  props: AgentChatPaneBodyProps,
  state: PaneState,
  escort: Escort,
  providerId: string,
): Promise<boolean> {
  const { presentation } = state.view
  try {
    const surface = presentation === 'split' ? undefined : presentation
    await switchProvider(props.wsId, state.shownChatId, providerId, surface)
  } catch (err: unknown) {
    const name = state.providers.find((p) => p.id === providerId)?.displayName ?? providerId
    toastSpawnFailure(err, name, 'switch to')
    return false
  }
  if (presentation === TERMINAL_VIEW) void escort.enterTerminal(providerId)
  return true
}

async function flagWhile<T>(
  setFlag: Dispatch<SetStateAction<boolean>>,
  run: () => Promise<T>,
): Promise<T> {
  setFlag(true)
  try {
    return await run()
  } finally {
    setFlag(false)
  }
}

function usePaneSwitch(props: AgentChatPaneBodyProps, state: PaneState, escort: Escort) {
  const [switchInFlight, setSwitchInFlight] = useState(false)
  const reviving = state.attach.attachment.state === REVIVING
  const switchBlocked =
    state.fields.working || switchInFlight || state.prompts.deliveryPending || reviving
  const handleSwitch = async (providerId: string): Promise<boolean> => {
    if (switchBlocked) return false
    return flagWhile(setSwitchInFlight, () => attemptSwitch(props, state, escort, providerId))
  }
  const chords = useEffectiveChordMap()
  const watched = props.isActivePane && props.isVisible
  const cycleProvider = () => {
    const next = nextProvider(state.providers, state.fields.activeProviderId)
    if (next) void handleSwitch(next.id)
  }
  useWindowChord({
    chord: chords[AGENT_CYCLE_PROVIDER],
    enabled: watched,
    wsId: props.wsId,
    onChord: cycleProvider,
  })
  return { switchBlocked, handleSwitch }
}

export function pressOnEmptySpace(e: MouseEvent, empty: (EventTarget | null)[], focus: () => void) {
  if (!empty.includes(e.target)) return
  e.preventDefault()
  focus()
}

function usePaneFocus(state: PaneState) {
  const { refs, attach, view } = state
  const attached = attach.attachment.state === ATTACHED
  const focusFromEmptySpace = (e: MouseEvent) => {
    if (!attached || view.presentation !== TERMINAL_VIEW) return
    pressOnEmptySpace(e, [refs.root.current, refs.column.current], () =>
      refs.terminalApi.current?.focus(),
    )
  }
  const focusFromSplitEmptySpace = (e: MouseEvent) => {
    if (!attached || e.target !== refs.terminalSurface.current) return
    e.preventDefault()
    view.setSplitFocus(TERMINAL_VIEW)
    refs.terminalApi.current?.focus()
  }
  return { focusFromEmptySpace, focusFromSplitEmptySpace }
}

export function usePaneActions(props: AgentChatPaneBodyProps, state: PaneState) {
  const staged = useStagedChoice(state.fields)
  const escort = useTerminalEscort(escortOptions(props, state))
  const switching = usePaneSwitch(props, state, escort)
  return { ...staged, escort, ...switching, ...usePaneFocus(state) }
}
