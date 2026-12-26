import type { DialogRequest } from '@/components/ui/primitive-dialog/dialog-request'

type Deliver = (request: DialogRequest) => void

class DialogQueue {
  private nextId = 1
  private deliver: Deliver | null = null
  private readonly backlog: DialogRequest[] = []

  requestId() {
    return this.nextId++
  }

  enqueue(request: DialogRequest) {
    if (!this.deliver) {
      this.backlog.push(request)
      return
    }

    this.deliver(request)
  }

  attach(deliver: Deliver) {
    this.deliver = deliver

    return () => {
      this.deliver = null
    }
  }

  drain() {
    return this.backlog.splice(0)
  }
}

export const dialogQueue = new DialogQueue()
