import type { ReactNode } from 'react'

export function CenteredState({ children }: { children: ReactNode }) {
  return <div className="rv-centered">{children}</div>
}
