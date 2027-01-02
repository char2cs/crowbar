import { followChatLifecycle } from '@/features/agent/stores/chat-lifecycle'
import { holdShownChatFeeds } from '@/features/panes/lib/chat/shown-chat-feeds'
import { followSavedSends } from '@/features/agent/stores/sending/unanswered/unanswered'
import { bootPane } from './pane/pane-boot'
import { ChatPaneMount } from './chat-pane/chat-pane-mount'
import { followChatHosts } from './chat-pane/follow-chat-hosts'
import { sweepDraftFiles } from './chat-pane/sweep-draft-files'
import { followVisibleHeight } from './surface/follow-visible-height'
import { followWindowHeader } from './window/follow-window-header'

const { client, container } = bootPane('core.chat')
followVisibleHeight(client)
followWindowHeader(client)
followChatLifecycle()
followSavedSends()
sweepDraftFiles(client)
await followChatHosts()
void holdShownChatFeeds()
new ChatPaneMount(container, client).start()
client.register()
