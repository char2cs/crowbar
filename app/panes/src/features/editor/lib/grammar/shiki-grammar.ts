import type { StateStack } from 'shiki/textmate'

export interface ShikiGrammar {
  tokenizeLine(
    line: string,
    prev: StateStack | null,
    timeLimit?: number,
  ): {
    readonly tokens: readonly {
      readonly startIndex: number
      readonly endIndex: number
      readonly scopes: string[]
    }[]
    readonly ruleStack: StateStack
  }
}
