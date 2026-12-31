import { createServer } from 'node:net'

const HOST = '127.0.0.1'
const SPARE_SECONDS = 25

export class DriverLink {
  constructor(spare = SPARE_SECONDS) {
    this.spare = spare
    this.waiting = new Map()
    this.next = 1
    this.text = ''
    this.socket = null
    this.gone = null
    this.connected = new Promise((resolve, reject) => {
      this.meet = resolve
      this.refuse = reject
    })
    this.connected.catch(() => {})
    this.lost = new Promise((resolve) => {
      this.end = resolve
    })
    this.server = createServer((socket) => this.take(socket))
  }

  listen() {
    return new Promise((resolve, reject) => {
      this.server.once('error', reject)
      this.server.listen(0, HOST, () => resolve(this.server.address().port))
    })
  }

  take(socket) {
    this.socket = socket
    socket.setEncoding('utf8')
    socket.on('data', (text) => this.read(text))
    socket.on('error', (error) => this.lose(`the driver's line broke: ${error.message}`))
    socket.on('close', () => this.lose('the driver hung up'))
    this.meet()
  }

  read(text) {
    const lines = (this.text + text).split('\n')
    this.text = lines.pop()
    for (const line of lines) this.hear(JSON.parse(line))
  }

  hear(answer) {
    const order = this.waiting.get(answer.id ?? this.waiting.keys().next().value)
    order?.resolve(answer)
  }

  lose(reason) {
    if (this.gone) return
    this.gone = new Error(reason)
    this.refuse(this.gone)
    this.end(this.gone)
    for (const order of this.waiting.values()) order.reject(this.gone)
  }

  async send(command, { settles, patience }) {
    await this.connected
    if (this.gone) throw this.gone
    const id = this.next++
    const answered = new Promise((resolve, reject) => this.waiting.set(id, { resolve, reject }))
    const seconds = patience + this.spare
    const silence = `the app does not answer: nothing was heard of it for ${seconds} seconds`
    const limit = setTimeout(() => this.lose(silence), seconds * 1000)
    this.socket.write(`${JSON.stringify({ id, settles, patience, command })}\n`)
    try {
      return await answered
    } finally {
      clearTimeout(limit)
      this.waiting.delete(id)
    }
  }

  close() {
    this.socket?.end()
    this.server.close()
  }
}
