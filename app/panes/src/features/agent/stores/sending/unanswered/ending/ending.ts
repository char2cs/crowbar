import type { ENDING } from '@/features/agent/stores/sending/unanswered/ending/endings'

export type Ending = (typeof ENDING)[keyof typeof ENDING]
