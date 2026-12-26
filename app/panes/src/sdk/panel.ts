import { page } from './page-api.js'
import type { PanelContext } from './payload/panel-context.js'

export const panel = {
  context(): PanelContext {
    const client = page()
    client.askPanelContext()
    return client.panelContext()
  },
  onContextChange(handler: (context: PanelContext) => void): () => void {
    return page().onPanelContext(handler)
  },
}
