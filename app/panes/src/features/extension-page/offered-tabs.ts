import type { ExtensionContribution } from '@/core/entities/extension/extension-contribution'
import type { ExtensionPageSpec } from '@/features/extension-page/extension-page-content'
import type { PaneParams } from '@/sdk/pane/pane-params'

type IdeTab = ExtensionContribution['ideTabs'][number]

export interface OfferedTab {
  extension: ExtensionContribution
  tab: IdeTab
}

const FOLDER_ONLY = 'folder'
const THREAD_PARAM = 'threadId'

export function threadTabs(contributions: readonly ExtensionContribution[]): OfferedTab[] {
  return contributions.flatMap((extension) =>
    extension.ideTabs.filter((tab) => tab.when !== FOLDER_ONLY).map((tab) => ({ extension, tab })),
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
