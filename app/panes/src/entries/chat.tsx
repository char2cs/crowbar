import { followChatLifecycle } from '@/features/agent/stores/chat-lifecycle'
import { holdShownChatFeeds } from '@/features/panes/lib/chat/shown-chat-feeds'
import { bootPane } from './pane-boot'
import { ChatPaneMount } from './chat-pane-mount'
import { followChatHosts } from './follow-chat-hosts'

const { client, container } = bootPane('core.chat')
followChatLifecycle()
await followChatHosts()
void holdShownChatFeeds()
new ChatPaneMount(container, client).start()
client.register()
