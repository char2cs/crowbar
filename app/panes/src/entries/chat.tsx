import { followChatLifecycle } from '@/features/agent/stores/chat-lifecycle'
import { holdShownChatFeeds } from '@/features/panes/lib/shown-chat-feeds'
import { bootPane } from './pane-boot'
import { ChatPaneMount } from './chat-pane-mount'
import { followChatHosts } from './follow-chat-hosts'
import { followWindowHeader } from './follow-window-header'

const { client, container } = bootPane('core.chat')
followWindowHeader(client)
followChatLifecycle()
await followChatHosts()
void holdShownChatFeeds()
new ChatPaneMount(container, client).start()
client.register()
