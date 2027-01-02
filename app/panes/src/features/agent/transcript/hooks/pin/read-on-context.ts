import { createContext } from 'react'
import type { TranscriptAnchor } from '@/features/agent/hooks/transcript/transcript-anchor'

export const ReadOnContext = createContext<TranscriptAnchor['letGo'] | null>(null)
