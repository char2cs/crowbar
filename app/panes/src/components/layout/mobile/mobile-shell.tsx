import { lazy, Suspense, useEffect, useRef, type ComponentProps } from 'react'
import { useStore } from 'zustand'
import { useNavigate, useRouterState } from '@tanstack/react-router'
import { CodeIcon, SidebarSimpleIcon } from '@phosphor-icons/react'
import { SidebarProvider } from '@/components/ui/sidebar/sidebar-provider'
import SettingsDialog from '@/features/settings/components/settings-dialog'
import { ExtensionDialog } from '@/features/extension-page/dialog/extension-dialog'
import { FontStyleInjector } from '@/features/settings/components/font-style-injector'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useMobileScreenStore } from '@/features/window/stores/viewport/mobile-screen-store'
import { useMobileNativeChrome } from '@/features/window/hooks/use-mobile-native-chrome'
import { useNativeSidebar } from '@/features/window/hooks/use-native-sidebar'
import { useUIState } from '@/features/window/stores/ui-state-store'
import { hasNativeChrome } from '@/features/window/native-chrome/native-chrome-bridge'
import { NativeExtensionsSettingsFeed } from '@/features/settings/components/mobile/native-extensions-settings-feed'
import { NativeAgentsSettingsFeed } from '@/features/settings/components/mobile/native-agents-settings-feed'
import { NativeHostsSettingsFeed } from '@/features/settings/components/mobile/native-hosts-settings-feed'
import { NativeHostPickerFeed } from '@/features/hosts/components/native-host-picker-feed'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { isRemovingThread } from '@/lib/store/local-operations'
import { IdeShellWorkspaceContent } from '../workspace/ide-shell-workspace-content'
import { SidebarToastOverlay } from '../sidebar-panel/sidebar-toast-overlay'
import { followPhoneFooter } from '@/features/agent/composer/new-thread-footer/slot-pull/follow-phone-footer'
import { useShellRouteState } from '../use-shell-route-state'
import { MobileIdeScreen } from './mobile-ide-screen'
import { MobileTopBar } from './mobile-top-bar'
import { useLaunchDraft } from './use-launch-draft'

const MobileChatList = lazy(() =>
  import('@/features/window/components/mobile/tree/mobile-chat-list').then((m) => ({
    default: m.MobileChatList,
  })),
)

const IDE = {
  label: 'Open IDE',
  icon: <CodeIcon size={20} />,
  onClick: () => useMobileScreenStore.getState().open('ide'),
}

const CHAT_LIST = {
  label: 'Open chat list',
  icon: <SidebarSimpleIcon size={20} />,
  onClick: () => useMobileScreenStore.getState().setChatListOpen(true),
}

type ShownHost = ReturnType<typeof useNativeSidebar>['shownHost']

interface NativeSettingsFeedsProps {
  spaceId: string | undefined
  agentsHostId: string | undefined
  shownHost: ShownHost
}

function NativeSettingsFeeds({ spaceId, agentsHostId, shownHost }: NativeSettingsFeedsProps) {
  const isSettingsOpen = useUIState((s) => s.isSettingsOpen)
  const isHostPickerOpen = useUIState((s) => s.isHostPickerOpen)
  if (!hasNativeChrome()) return null
  return (
    <>
      {isSettingsOpen && agentsHostId && (
        <HostSettingsFeeds key={agentsHostId} hostId={agentsHostId} spaceId={spaceId} />
      )}
      {isSettingsOpen && <NativeHostsSettingsFeed shownHost={shownHost} />}
      {isHostPickerOpen && <NativeHostPickerFeed shownHost={shownHost} />}
    </>
  )
}

function ShellChrome() {
  const isSettingsOpen = useUIState((s) => s.isSettingsOpen)
  return (
    <>
      <ExtensionDialog />
      <SettingsDialog
        isOpen={isSettingsOpen && !hasNativeChrome()}
        onClose={() => useUIState.getState().setIsSettingsDialogVisible(false)}
      />
      <FontStyleInjector />
      <SidebarToastOverlay sidebarOpen={false} sidebarSide="left" />
    </>
  )
}

function BrowserChatList(list: ComponentProps<typeof MobileChatList>) {
  const open = useMobileScreenStore((s) => s.chatListOpen)
  if (!open || hasNativeChrome()) return null
  return (
    <Suspense fallback={null}>
      <MobileChatList {...list} />
    </Suspense>
  )
}

export function MobileShell() {
  const route = useShellRouteState()
  const navigate = useNavigate()
  const screen = useMobileScreenStore((s) => s.screen)
  const agentsHostId = route.allProjects.find((p) => p.id === route.activeProjectId)?.hostId
  const wsId = route.effectiveActiveWorkspaceId
  const hasChat = useStore(windowPaneStore, (s) => Boolean(s.panes[s.activePaneId]?.chatId))
  useNewThreadScreens(route, navigate)
  const { shownHost, snapshot, send } = useNativeSidebar({
    activeProjectId: route.activeProjectId,
    projects: route.allProjects,
    onSelectProject: route.handleSelectProject,
  })
  useMobileNativeChrome({ ide: hasChat, shownHost })

  return (
    <SidebarProvider className="h-dvh min-h-0 flex-1 text-foreground" open={false}>
      <div className="flex h-full w-full flex-col bg-background">
        <MobileTopBar leading={CHAT_LIST} trailing={{ ...IDE, disabled: !hasChat }} />
        <div className="flex min-h-0 flex-1 flex-col pb-[env(safe-area-inset-bottom)]">
          <IdeShellWorkspaceContent
            effectiveActiveWorkspaceId={wsId}
            paneWsIds={route.paneWsIds}
            viewWsIds={route.viewWsIds}
            showViewTabs={false}
          />
        </div>
      </div>
      <MobileIdeScreen hidden={screen !== 'ide'} />
      <BrowserChatList snapshot={snapshot} send={send} />
      <NativeSettingsFeeds
        spaceId={route.activeProjectId}
        agentsHostId={agentsHostId}
        shownHost={shownHost}
      />
      <ShellChrome />
    </SidebarProvider>
  )
}

function HostSettingsFeeds({ hostId, spaceId }: { hostId: string; spaceId?: string }) {
  const hostName = useHostConfigStore((s) => s.hosts.find((h) => h.id === hostId)?.name ?? '')
  return (
    <>
      <NativeAgentsSettingsFeed hostId={hostId} hostName={hostName} />
      <NativeExtensionsSettingsFeed hostId={hostId} hostName={hostName} spaceId={spaceId} />
    </>
  )
}

function useNewThreadScreens(
  route: ReturnType<typeof useShellRouteState>,
  navigate: Parameters<typeof useLaunchDraft>[2],
) {
  useLaunchDraft(route.activeProjectId, route.homeWorkspaceId, navigate)
  useEffect(() => followPhoneFooter(), [])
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
    useMobileScreenStore.getState().setChatListOpen(false)
  }, [pathname, chatId])
}
