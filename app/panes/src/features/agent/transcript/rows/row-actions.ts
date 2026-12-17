import type { FailureActions } from '@/features/agent/transcript/lib/failure-actions'
import type { NoticeActions } from '@/features/agent/transcript/lib/notice-actions'
import type { PromptActions } from '@/features/agent/transcript/rows/prompt-actions'

export type RowActions = PromptActions & FailureActions & NoticeActions
