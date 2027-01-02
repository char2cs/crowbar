import type { ReactNode } from 'react'

export function LiveHeading({ children }: { children: ReactNode }) {
  return (
    <span className="verb" data-testid="agent-working-heading" aria-live="polite">
      {children}
    </span>
  )
}
