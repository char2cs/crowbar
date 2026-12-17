import type { TerminalSearchBarProps } from '../components/terminal-search-bar-props'

export interface TerminalSearchState {
  isVisible: boolean
  open(): void
  close(): void
  barProps: TerminalSearchBarProps
}
