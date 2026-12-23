import { useNavigate } from '@tanstack/react-router'
import { handleCreateHomeThread } from '@/components/layout/action/home-actions'
import { openHomeChat } from '@/components/layout/action/open-actions'
import { extensionStore } from '@/core/entities/extension/extension-store'
import { pageSpec, threadTabs } from '@/features/extension-page/offered-tabs'
import { askAsPage } from '@/features/extension-page/frame/page-actions'
import type { PageOwner } from '@/features/extension-page/frame/page-session'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { report } from '@/lib/errors/report'
import { UserFacingError } from '@/lib/errors/user-facing-error'

const SETTINGS_COMMAND = /^settings\.extensions\.[a-z][a-z0-9-]*$/

interface Then {
  kind?: unknown
  tab?: unknown
  params?: { id: string; value: string }[]
  thread?: unknown
  mode?: unknown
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

export function usePageFollowUps(place: Place) {
  const navigate = useNavigate()
  const { spaceId } = place.owner

  const openThread = (threadId: string) => {
    showChat()
    void openHomeChat(spaceId, spaceId, threadId, navigate)
  }
  const openNewThread = () => {
    showChat()
    void handleCreateHomeThread(spaceId, spaceId, navigate)
  }

  const followUp = (answered: unknown) => {
    const then = (answered ?? {}) as Then
    if (then.kind === 'open-ide-tab') return openOwnTab(place, then.tab, then.params)
    if (then.kind === 'open-thread' && typeof then.thread === 'string') openThread(then.thread)
    if (then.kind === 'open-new-thread') openNewThread()
  }

  const post = async (action: string) => {
    const answer = await askAsPage(place.owner, action, undefined)
    if ('then' in answer) followUp(answer.then)
    if ('error' in answer) {
      report(new UserFacingError(answer.error.message), { action: 'Run the command' })
    }
  }

  const command = (name: string) => {
    if (SETTINGS_COMMAND.test(name)) {
      return useUIState.getState().openSettingsDialog('extensions')
    }
    const declared = ownExtension(place)?.commands.find((found) => found.id === name)
    if (!declared) return
    if (declared.opens?.ideTab) return openOwnTab(place, declared.opens.ideTab)
    if (!declared.opens) void post(declared.id)
  }

  return { followUp, command }
}
