import { page } from './page-api'
import type { PanelContext } from './payload/panel-context'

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
