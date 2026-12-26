import type { ReviewThreadError } from './review-thread-error'

export interface ThreadActionContext {
  wsId: string
  resolveAuthor(): Promise<string | undefined>
  fail(error: ReviewThreadError | null): void
}
