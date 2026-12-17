import type { TerminalSearchOptions } from './terminal-search-options'

export interface TerminalSearchBarProps {
  isVisible: boolean
  onSearch(term: string, options: TerminalSearchOptions): void
  onNext(term: string, options: TerminalSearchOptions): void
  onPrevious(term: string, options: TerminalSearchOptions): void
  onClose(): void
  currentMatch: number
  totalMatches: number
}
