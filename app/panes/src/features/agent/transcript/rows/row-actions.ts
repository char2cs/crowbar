import type { FailureActions } from '@/features/agent/transcript/lib/failure/failure-actions'
import type { NoticeActions } from '@/features/agent/transcript/lib/notice/notice-actions'
import type { PromptActions } from '@/features/agent/transcript/rows/message/prompt-actions'

export type RowActions = PromptActions & FailureActions & NoticeActions
