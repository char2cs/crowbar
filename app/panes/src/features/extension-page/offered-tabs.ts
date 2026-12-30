import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import type { ExtensionPageSpec } from '@/features/extension-page/content/extension-page-spec'
import type { PaneParams } from '@/sdk/pane/pane-params'

type IdeTab = ExtensionContribution['ideTabs'][number]

interface OfferedTab {
  extension: ExtensionContribution
  tab: IdeTab
}

const NOT_ON_A_PHONE: readonly string[] = ['folder', 'own-thread']
const THREAD_PARAM = 'threadId'

function reachesEveryThread({ when }: IdeTab): boolean {
  return when.length === 0 || when.some((place) => !NOT_ON_A_PHONE.includes(place))
}

export function threadTabs(contributions: readonly ExtensionContribution[]): OfferedTab[] {
  return contributions.flatMap((extension) =>
    extension.ideTabs.flatMap((tab) => (reachesEveryThread(tab) ? [{ extension, tab }] : [])),
  )
}

export function pageSpec(
  { extension, tab }: OfferedTab,
  { threadId, workspaceId, extra }: { threadId: string; workspaceId: string; extra?: PaneParams },
): ExtensionPageSpec {
  return {
    type: 'extensionPage',
    extensionId: extension.id,
    extensionName: extension.name,
    tabId: tab.id,
    title: tab.title,
    icon: tab.icon,
    params: { ...extra, [THREAD_PARAM]: threadId },
    workspaceId,
  }
}

export function nativeIconName(declared: string): string {
  return declared
    .split('-')
    .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
    .join('')
}
