import type { Problem } from '@/lib/errors/problem'

export class WatchRefusal extends Error {
  constructor(readonly problem: Problem) {
    super(problem.message)
    this.name = 'WatchRefusal'
  }
}
