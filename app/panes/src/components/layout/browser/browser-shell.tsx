import { lazy, Suspense, useEffect, useRef, type ComponentProps } from 'react'
import { useStore } from 'zustand'
import { useNavigate, useRouterState } from '@tanstack/react-router'
import { CodeIcon, SidebarSimpleIcon } from '@phosphor-icons/react'
import { SidebarProvider } from '@/components/ui/sidebar/sidebar-provider'
import SettingsDialog from '@/features/settings/components/settings-dialog'
import { FontStyleInjector } from '@/features/settings/components/font-style-injector'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useScreenStore } from '@/features/window/stores/viewport/screen-store'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { isRemovingThread } from '@/lib/store/local-operations'
import { IdeShellWorkspaceContent } from '../workspace/ide-shell-workspace-content'
import { SidebarToastOverlay } from '../sidebar-panel/sidebar-toast-overlay'
import { followShownFooter } from '@/features/agent/composer/new-thread-footer/slot-pull/follow-shown-footer'
import { useShellRouteState } from '../use-shell-route-state'
import { IdeScreen } from './ide-screen'
import { TopBar } from './top-bar'
import { useLaunchDraft } from './use-launch-draft'

const ThreadList = lazy(() =>
  import('@/features/window/components/threads/thread-list').then((m) => ({
    default: m.ThreadList,
  })),
)

const IDE = {
  label: 'Open IDE',
  icon: <CodeIcon size={20} />,
  onClick: () => useScreenStore.getState().open('ide'),
}

const CHAT_LIST = {
  label: 'Open chat list',
  icon: <SidebarSimpleIcon size={20} />,
  onClick: () => useScreenStore.getState().setChatListOpen(true),
}

function ShellChrome() {
  const isSettingsOpen = useUIState((s) => s.isSettingsOpen)
  return (
    <>
      <SettingsDialog
        isOpen={isSettingsOpen}
        onClose={() => useUIState.getState().setIsSettingsDialogVisible(false)}
      />
      <FontStyleInjector />
      <SidebarToastOverlay sidebarOpen={false} sidebarSide="left" />
    </>
  )
}

function OpenThreadList(list: ComponentProps<typeof ThreadList>) {
  const open = useScreenStore((s) => s.chatListOpen)
  if (!open) return null
  return (
    <Suspense fallback={null}>
      <ThreadList {...list} />
    </Suspense>
  )
}

export function BrowserShell() {
  const route = useShellRouteState()
  const navigate = useNavigate()
  const screen = useScreenStore((s) => s.screen)
  const wsId = route.effectiveActiveWorkspaceId
  const hasChat = useStore(windowPaneStore, (s) => Boolean(s.panes[s.activePaneId]?.chatId))
  useNewThreadScreens(route, navigate)

  return (
    <SidebarProvider className="h-dvh min-h-0 flex-1 text-foreground" open={false}>
      <div className="flex h-full w-full flex-col bg-background">
        <TopBar leading={CHAT_LIST} trailing={{ ...IDE, disabled: !hasChat }} />
        <div className="flex min-h-0 flex-1 flex-col pb-[env(safe-area-inset-bottom)]">
          <IdeShellWorkspaceContent
            effectiveActiveWorkspaceId={wsId}
            paneWsIds={route.paneWsIds}
            viewWsIds={route.viewWsIds}
            showViewTabs={false}
          />
        </div>
      </div>
      <IdeScreen hidden={screen !== 'ide'} />
      <OpenThreadList
        spaceId={route.activeProjectId}
        projects={route.allProjects}
        onSelectProject={route.handleSelectProject}
      />
      <ShellChrome />
    </SidebarProvider>
  )
}

function useNewThreadScreens(
  route: ReturnType<typeof useShellRouteState>,
  navigate: Parameters<typeof useLaunchDraft>[2],
) {
  useLaunchDraft(route.activeProjectId, route.homeWorkspaceId, navigate)
  useEffect(() => followShownFooter(), [])
  useCloseChatListOnNavigation()
}

interface Shown {
  pathname: string
  chatId: string | null
}

function leftByRemoval(last: Shown, now: Shown): boolean {
  const left = last.chatId
  if (!left) return false
  const panes = Object.values(windowPaneStore.getState().panes)
  if (panes.some((pane) => pane.chatId === left)) return false
  const nothingInstead = !now.chatId && now.pathname === last.pathname
  return nothingInstead || isRemovingThread(left)
}

function useCloseChatListOnNavigation() {
  const pathname = useRouterState({ select: (state) => state.location.pathname })
  const chatId = useStore(windowPaneStore, (s) => s.panes[s.activePaneId]?.chatId ?? null)
  const lastShown = useRef<Shown>({ pathname, chatId })
  useEffect(() => {
    const last = lastShown.current
    if (last.pathname === pathname && last.chatId === chatId) return
    lastShown.current = { pathname, chatId }
    if (leftByRemoval(last, { pathname, chatId })) return
    useScreenStore.getState().setChatListOpen(false)
  }, [pathname, chatId])
}
