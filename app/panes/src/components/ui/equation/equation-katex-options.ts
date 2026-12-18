import type { useEquationElement } from '@platejs/math/react'

type EquationOptions = Parameters<typeof useEquationElement>[0]['options']

export const EQUATION_KATEX_OPTIONS: EquationOptions = {
  displayMode: true,
  errorColor: '#cc0000',
  fleqn: false,
  leqno: false,
  macros: { '\\f': '#1f(#2)' },
  output: 'htmlAndMathml',
  strict: 'warn',
  throwOnError: false,
  trust: false,
}
