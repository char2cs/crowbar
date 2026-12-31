import type { PaneClient } from '@/sdk/pane/pane-client'
import { useShellSheets } from '@/lib/shell/sheet/shell-sheets'

export function followShellSheets(client: Pick<PaneClient, 'onShellDraws' | 'wish'>): () => void {
  useShellSheets.setState({ ask: (wish, onAnswer) => client.wish(wish, onAnswer) })
  return client.onShellDraws((parts) => useShellSheets.setState({ parts }))
}
