import type { WishAnswer } from './answer/wish-answer.js'
import type { OpenWish } from './open-wish.js'
import type { Wish } from './wish.js'
import type { WishFrame } from './wish-frame.js'

interface Waiting {
  answersOnce: boolean
  onAnswer(answer: WishAnswer): void
}

const isAnsweredOnce = ({ kind }: Wish): boolean =>
  kind === 'menu' || kind === 'name' || kind === 'confirm'

export class OpenWishes {
  private readonly waiting = new Map<number, Waiting>()

  constructor(private readonly send: (frame: WishFrame) => void) {}

  show(id: number, wish: Wish, onAnswer: (answer: WishAnswer) => void): OpenWish {
    this.waiting.set(id, { answersOnce: isAnsweredOnce(wish), onAnswer })
    this.send({ kind: 'sheet.show', id, wish })
    return {
      change: (changed) => this.change(id, changed),
      close: () => this.close(id),
    }
  }

  answer(id: number, answer: WishAnswer): void {
    const waiting = this.waiting.get(id)
    if (!waiting) return
    if (waiting.answersOnce || answer.kind === 'closed') this.waiting.delete(id)
    waiting.onAnswer(answer)
  }

  private change(id: number, wish: Wish): void {
    if (this.waiting.has(id)) this.send({ kind: 'sheet.change', id, wish })
  }

  private close(id: number): void {
    if (this.waiting.delete(id)) this.send({ kind: 'sheet.close', id })
  }
}
