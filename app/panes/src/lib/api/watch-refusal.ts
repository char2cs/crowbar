import type { Problem } from '@/lib/errors/problem/problem'

export class WatchRefusal extends Error {
  constructor(readonly problem: Problem) {
    super(problem.message)
    this.name = 'WatchRefusal'
  }
}
