import type { RpcAnswer } from '../payload/rpc/rpc-answer.js'
import type { RpcAnswerPart } from '../payload/rpc/rpc-answer-part.js'

export class AnswerParts {
  private readonly held = new Map<number, string[]>()

  join({ id, text, last }: RpcAnswerPart): RpcAnswer | null {
    const texts = this.held.get(id) ?? []
    texts.push(text)
    this.held.set(id, texts)
    if (!last) return null
    this.held.delete(id)
    return JSON.parse(texts.join('')) as RpcAnswer
  }
}
