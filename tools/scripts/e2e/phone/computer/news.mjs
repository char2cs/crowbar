import { Signal } from './signal.mjs'

export class News extends Signal {
  constructor(origin, access = {}) {
    super()
    const { tls, headers } = access
    this.socket = new WebSocket(`${origin.replace(/^http/, 'ws')}/v1/stream`, {
      tls,
      headers,
    })
    this.scopes = new Set()
    this.opened = new Promise((resolve, reject) => {
      this.socket.addEventListener('open', resolve)
      this.socket.addEventListener('close', () => reject(new Error('the stream was refused')))
    })
    this.opened.catch(() => {})
    this.socket.addEventListener('message', () => this.ring())
  }

  async follow(scope) {
    await this.opened
    if (this.scopes.has(scope)) return
    this.scopes.add(scope)
    this.socket.send(JSON.stringify({ op: 'sub', scope }))
  }

  close() {
    this.socket.close()
  }
}
