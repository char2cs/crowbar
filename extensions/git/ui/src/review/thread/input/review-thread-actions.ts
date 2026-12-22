import {
  deleteMessage,
  deleteThread,
  editMessage,
  openThread,
  reopenThread,
  replyToThread,
  resolveThread,
} from '@/review/gitcall/review-api'
import type { NewThreadInput } from './new-thread-input'
import type { ReviewThreadError } from '@/review/thread/model/review-thread-error'
import type { ThreadActionContext } from '@/review/thread/model/thread-action-context'

async function guarded(
  context: ThreadActionContext,
  failure: ReviewThreadError,
  task: () => Promise<unknown>,
): Promise<boolean> {
  context.fail(null)
  try {
    await task()
    return true
  } catch {
    context.fail(failure)
    return false
  }
}

async function edit(
  context: ThreadActionContext,
  threadId: string,
  messageId: string,
  body: string,
): Promise<void> {
  context.fail(null)
  try {
    await editMessage(context.wsId, threadId, messageId, body)
  } catch (err) {
    context.fail({ threadId, msg: 'Failed to edit comment' })
    throw err
  }
}

export function buildThreadActions(context: ThreadActionContext) {
  const { wsId } = context
  const asUser = async () => ({ author: await context.resolveAuthor(), isAgent: false })
  return {
    postThread: (input: NewThreadInput) =>
      guarded(context, { msg: 'Failed to post comment' }, async () =>
        openThread(wsId, { ...input, ...(await asUser()) }),
      ),
    reply: (threadId: string, body: string) =>
      guarded(context, { threadId, msg: 'Failed to post reply' }, async () =>
        replyToThread(wsId, threadId, { ...(await asUser()), body }),
      ),
    resolve: async (threadId: string) => void (await resolveThread(wsId, threadId)),
    reopen: async (threadId: string) => void (await reopenThread(wsId, threadId)),
    edit: (threadId: string, messageId: string, body: string) =>
      edit(context, threadId, messageId, body),
    removeMessage: (threadId: string, messageId: string) =>
      guarded(context, { threadId, msg: 'Failed to delete comment' }, () =>
        deleteMessage(wsId, threadId, messageId),
      ),
    removeThread: (threadId: string) =>
      guarded(context, { threadId, msg: 'Failed to delete thread' }, () =>
        deleteThread(wsId, threadId),
      ),
  }
}
