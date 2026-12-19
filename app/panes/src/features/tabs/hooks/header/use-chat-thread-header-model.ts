<<<<<<< HEAD:app/panes/src/features/tabs/hooks/header/use-chat-thread-header-model.ts
import { useChatTitle } from '@/features/agent/hooks/chat/use-chat-title'
import { useChatWorking } from '@/features/agent/hooks/chat/use-chat-entity'
import { selectHomeTrees, selectProjects, useSelect } from '@/core/entities/selection/select'
import type { HomeTree } from '@/core/entities/sidebar/home-tree'
import { PROJECT_KIND, type ChatHeaderModel } from '@/features/tabs/hooks/header/chat-header-model'
import { type ChatHeaderProject } from '@/features/tabs/hooks/header/chat-header-project'
=======
import { useChatTitle } from '@/features/agent/hooks/chat/use-chat-title'
import { useChatWorking } from '@/features/agent/hooks/chat/use-chat-entity'
import { selectHomeTrees, selectProjects, useSelect } from '@/core/entities/selection/select'
import type { HomeTree } from '@/core/entities/sidebar/home-tree'
import { PROJECT_KIND, type ChatHeaderModel } from '@/features/tabs/hooks/header/chat-header-model'
import { type ChatHeaderProject } from '@/features/tabs/hooks/header/chat-header-project'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/tabs/hooks/use-chat-thread-header-model.ts
type ChatPlace = Pick<ChatHeaderModel, 'lead' | 'route'>

const NO_PLACE: ChatPlace = { lead: null, route: null }

function homeProjectIdOf(trees: Record<string, HomeTree>, chatId: string): string | null {
  const home = Object.keys(trees).find((id) => trees[id].chats.some((c) => c.id === chatId))
  return home ?? null
}

function placeOf(project: ChatHeaderProject): ChatPlace {
  const { id, name, avatarEmoji, avatarUrl } = project
  return {
    lead: { kind: PROJECT_KIND, project: { id, name, avatarEmoji, avatarUrl } },
    route: { kind: PROJECT_KIND, name },
  }
}

function projectOf(projects: ChatHeaderProject[], id: string | null): ChatHeaderProject | null {
  return projects.find((project) => project.id === id) ?? null
}

export function useChatPlace(chatId: string): ChatPlace {
  const homeProjectId = useSelect((s) => homeProjectIdOf(selectHomeTrees(s), chatId))
  const project = useSelect((s) => projectOf(selectProjects(s), homeProjectId))
  return project ? placeOf(project) : NO_PLACE
}

export function useChatThreadHeaderModel(chatId: string): ChatHeaderModel {
  const title = useChatTitle(chatId)
  const working = useChatWorking(chatId)
  return { title, working, ...useChatPlace(chatId) }
}
