import type { ISearchOptions } from '@xterm/addon-search'
import type { Terminal } from '@xterm/xterm'
import { useCallback, useEffect, useState } from 'react'
import { resolveCssVar } from '@/features/editor/palette/resolve-css-color'
import type { TerminalSearchOptions } from '../../components/search/terminal-search-options'
import type { TerminalAddons } from '../addon/terminal-addons'
import type { TerminalSearchState } from './terminal-search-state'

const EMPTY_RESULTS = { current: 0, total: 0 }

interface ResultsChange {
  resultIndex: number
  resultCount: number
}

function searchOptions(options: TerminalSearchOptions): ISearchOptions {
  const rootStyles = getComputedStyle(document.documentElement)
  const selected = resolveCssVar('--primary') ?? '#3b82f6'
  const accent = rootStyles.getPropertyValue('--color-accent').trim() || '#60a5fa'
  const border = rootStyles.getPropertyValue('--color-border').trim() || '#4b5563'
  const decorations = {
    matchBackground: selected,
    matchBorder: border,
    matchOverviewRuler: selected,
    activeMatchBackground: accent,
    activeMatchBorder: border,
    activeMatchColorOverviewRuler: accent,
  }
  const { caseSensitive, wholeWord, regex } = options
  return { caseSensitive, wholeWord, regex, decorations }
}

function incrementalOptions(options: TerminalSearchOptions): ISearchOptions {
  return { ...searchOptions(options), incremental: true }
}

function resultsOf({ resultIndex, resultCount }: ResultsChange) {
  const current = resultCount > 0 && resultIndex >= 0 ? resultIndex + 1 : 0
  return { current, total: resultCount }
}

function useSearchResults(addons: TerminalAddons | null) {
  const [results, setResults] = useState(EMPTY_RESULTS)
  useEffect(() => {
    if (!addons) return
    const disposable = addons.searchAddon.onDidChangeResults((change) =>
      setResults(resultsOf(change)),
    )
    return () => disposable.dispose()
  }, [addons])
  return [results, setResults] as const
}

type SetResults = (results: typeof EMPTY_RESULTS) => void

function useClearSearch(
  terminal: Terminal | null,
  addons: TerminalAddons | null,
  setResults: SetResults,
) {
  return useCallback(() => {
    addons?.searchAddon.clearDecorations()
    terminal?.clearSelection()
    setResults(EMPTY_RESULTS)
  }, [addons, terminal, setResults])
}

function useStep(addons: TerminalAddons | null, direction: 'findNext' | 'findPrevious') {
  return useCallback(
    (term: string, options: TerminalSearchOptions) => {
      if (!term || !addons) return
      addons.searchAddon[direction](term, searchOptions(options))
    },
    [addons, direction],
  )
}

export function useTerminalSearch(
  terminal: Terminal | null,
  addons: TerminalAddons | null,
): TerminalSearchState {
  const [isVisible, setIsVisible] = useState(false)
  const [results, setResults] = useSearchResults(addons)

  const clear = useClearSearch(terminal, addons, setResults)

  const open = useCallback(() => setIsVisible(true), [])
  const close = useCallback(() => {
    setIsVisible(false)
    clear()
    terminal?.focus()
  }, [clear, terminal])

  const onSearch = useCallback(
    (term: string, options: TerminalSearchOptions) => {
      if (!term || !addons) return clear()
      const found = addons.searchAddon.findNext(term, incrementalOptions(options))
      if (!found) setResults(EMPTY_RESULTS)
    },
    [addons, clear, setResults],
  )
  const onNext = useStep(addons, 'findNext')
  const onPrevious = useStep(addons, 'findPrevious')

  const currentMatch = results.current
  const totalMatches = results.total
  const barProps = {
    isVisible,
    onSearch,
    onNext,
    onPrevious,
    onClose: close,
    currentMatch,
    totalMatches,
  }
  return { isVisible, open, close, barProps }
}
