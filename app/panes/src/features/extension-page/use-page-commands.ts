import { useNavigate } from '@tanstack/react-router'
import { declaredDraft, openDraftThread } from '@/components/layout/action/home-actions'
import { openHomeChat } from '@/components/layout/action/open-actions'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { pageSpec, threadTabs } from '@/features/extension-page/offered-tabs'
import { postAction } from '@/features/extension-page/frame/session/page-actions'
import type { PageOwner } from '@/features/extension-page/frame/session/page-owner'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { report } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'

const COMMAND_FAILED = 'Run the command'
const SETTINGS_COMMAND = /^settings\.extensions\.[a-z][a-z0-9-]*$/

interface Then {
  kind?: unknown
  tab?: unknown
  params?: { id: string; value: string }[]
  thread?: unknown
  parent?: string
  mode?: string
}

interface Place {
  owner: PageOwner
  paneId: string
  workspaceId: string
}

function showChat(): void {
  useMobileScreenStore.getState().setFilesOpen(false)
  useMobileScreenStore.getState().back()
}

function ownExtension({ owner }: Place) {
  const contributions = extensionStore.getState().hosts[owner.hostId]?.contributions
  return contributions?.find((extension) => extension.id === owner.extensionId)
}

function openOwnTab(place: Place, tabId: unknown, params: Then['params'] = []): void {
  const extension = ownExtension(place)
  const found = threadTabs(extension ? [extension] : []).find(({ tab }) => tab.id === tabId)
  const { threadId } = place.owner
  if (!found || !threadId) return
  const extra = Object.fromEntries(params.map(({ id, value }) => [id, value]))
  const spec = pageSpec(found, { threadId, workspaceId: place.workspaceId, extra })
  windowPaneStore.getState().bufferActions.openContent(spec, { paneId: place.paneId })
}

type Navigate = ReturnType<typeof useNavigate>

interface Following extends Place {
  navigate: Navigate
}

function openThread({ owner, navigate }: Following, threadId: string): void {
  showChat()
  void openHomeChat(owner.spaceId, owner.spaceId, threadId, navigate)
}

function openNewThread({ owner, navigate }: Following, { parent, mode }: Then): void {
  const at = { spaceId: owner.spaceId, folderId: parent ?? '', parentThreadId: '' }
  const draft = declaredDraft(at, mode, COMMAND_FAILED)
  if (!draft) return
  showChat()
  void openDraftThread(draft, navigate)
}

function followThen(place: Following, answered: unknown): void {
  const then = (answered ?? {}) as Then
  if (then.kind === 'open-ide-tab') return openOwnTab(place, then.tab, then.params)
  if (then.kind === 'open-thread' && typeof then.thread === 'string') openThread(place, then.thread)
  if (then.kind === 'open-new-thread') openNewThread(place, then)
}

async function postCommand(place: Following, action: string): Promise<void> {
  const answer = await postAction(place.owner, { action, origin: 'user' })
  if ('then' in answer) followThen(place, answer.then)
  if ('error' in answer) {
    report(new UserFacingError(answer.error.message), { action: COMMAND_FAILED })
  }
}

function runCommand(place: Following, name: string): void {
  if (SETTINGS_COMMAND.test(name)) return useUIState.getState().openSettingsDialog('extensions')
  const declared = ownExtension(place)?.commands.find((found) => found.id === name)
  if (!declared) return
  if (declared.opens?.ideTab) return openOwnTab(place, declared.opens.ideTab)
  if (!declared.opens) void postCommand(place, declared.id)
}

export function usePageCommands(place: Place) {
  const navigate = useNavigate()
  return (name: string) => runCommand({ ...place, navigate }, name)
}
