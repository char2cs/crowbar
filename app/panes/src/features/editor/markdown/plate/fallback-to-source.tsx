import { useEffect } from 'react'

interface FallbackToSourceProps {
  onMount: () => void
}

export function FallbackToSource({ onMount }: FallbackToSourceProps) {
  useEffect(onMount, [onMount])
  return (
    <div className="flex h-full items-center justify-center p-8 text-sm text-muted-foreground">
      Rich markdown failed to load — switching to source view.
    </div>
  )
}
