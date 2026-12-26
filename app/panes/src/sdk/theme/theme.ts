import type { PaneClient } from '../pane/pane-client.js'

const CROSSFADE = 'data-theme-crossfade'
const THEME_TYPE = 'theme-type'

export function followTheme(
  client: Pick<PaneClient, 'onTheme'>,
  root: HTMLElement = document.documentElement,
): () => void {
  let published: string[] = []
  let type: string | undefined
  const clear = () => published.forEach((name) => root.style.removeProperty(`--${name}`))
  const stop = client.onTheme((tokens) => {
    root.toggleAttribute(CROSSFADE, published.length > 0 && tokens[THEME_TYPE] === type)
    type = tokens[THEME_TYPE]
    clear()
    published = Object.keys(tokens)
    Object.entries(tokens).forEach(([name, value]) => root.style.setProperty(`--${name}`, value))
  })
  return () => {
    stop()
    clear()
    root.removeAttribute(CROSSFADE)
  }
}
