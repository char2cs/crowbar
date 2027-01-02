interface RecalledThread {
  hostId: string
  spaceId: string
}

type Recall = (threadId: string) => RecalledThread | null

class ThreadRecallSlot {
  private recall: Recall = () => null

  register(recall: Recall): void {
    this.recall = recall
  }

  of(threadId: string): RecalledThread | null {
    return this.recall(threadId)
  }
}

const slot = new ThreadRecallSlot()

export const registerThreadRecall = (recall: Recall): void => slot.register(recall)

export const recalledThread = (threadId: string): RecalledThread | null => slot.of(threadId)
