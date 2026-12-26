import type { TerminalSearchBarProps } from '../../components/search/terminal-search-bar-props'

export interface TerminalSearchState {
  isVisible: boolean
  open(): void
  close(): void
  barProps: TerminalSearchBarProps
}
