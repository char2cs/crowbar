import { bootPane } from './pane/pane-boot'
import { BufferPaneMount } from './buffer/buffer-pane-mount'
import { DocumentPaneHost } from './document/document-pane-host'
import { followDocumentText } from './document/document-session'

const { client, container } = bootPane('core.editor')
followDocumentText(client)
new BufferPaneMount(container, client, <DocumentPaneHost client={client} />).start()
client.register()
