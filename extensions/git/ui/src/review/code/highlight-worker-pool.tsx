import { WorkerPoolContextProvider } from '@pierre/diffs/react'
import HighlightWorker from '@pierre/diffs/worker/worker.js?worker'
import { useState, type ReactNode } from 'react'
import { REVIEW_TOKENIZE_MAX_LINE_LENGTH } from './review-code-view-options'

const HIGHLIGHT_POOL_SIZE = 2

function createHighlightWorker(): Worker {
  return new HighlightWorker()
}

function canUseWorkerPool(): boolean {
  if (typeof Worker === 'undefined') return false
  try {
    createHighlightWorker().terminate()
    return true
  } catch {
    return false
  }
}

export function HighlightWorkerPool({ children }: { children: ReactNode }) {
  const [usable] = useState(canUseWorkerPool)
  if (!usable) return <>{children}</>
  return (
    <WorkerPoolContextProvider
      poolOptions={{ workerFactory: createHighlightWorker, poolSize: HIGHLIGHT_POOL_SIZE }}
      highlighterOptions={{ tokenizeMaxLineLength: REVIEW_TOKENIZE_MAX_LINE_LENGTH }}
    >
      {children}
    </WorkerPoolContextProvider>
  )
}
