import { connect, createServer } from 'node:net'

const HERE = '127.0.0.1'

export class Detour {
  constructor(target) {
    this.target = target
    this.pairs = new Set()
    this.isHeld = false
    this.server = null
    this.port = null
  }

  open(port = 0) {
    this.server = createServer((phone) => this.lead(phone))
    return new Promise((resolve, reject) => {
      this.server.once('error', reject)
      this.server.listen(port, HERE, () => {
        this.port = this.server.address().port
        resolve(this.port)
      })
    })
  }

  lead(phone) {
    const pair = [phone, connect(this.target, HERE)]
    this.pairs.add(pair)
    for (const side of pair) {
      side.on('error', () => this.part(pair))
      side.on('close', () => this.part(pair))
    }
    if (this.isHeld) return hold(pair)
    flow(pair)
  }

  part(pair) {
    this.pairs.delete(pair)
    for (const side of pair) side.destroy()
  }

  dropConnections() {
    for (const pair of [...this.pairs]) this.part(pair)
  }

  hold() {
    this.isHeld = true
    for (const pair of this.pairs) hold(pair)
  }

  letGo() {
    this.isHeld = false
    for (const pair of this.pairs) flow(pair)
  }

  async cut() {
    const { server } = this
    if (!server) return
    this.server = null
    const closed = new Promise((resolve) => server.close(resolve))
    this.dropConnections()
    await closed
  }

  comeBack(port = this.port) {
    return this.open(port)
  }
}

function flow([phone, computer]) {
  phone.pipe(computer)
  computer.pipe(phone)
}

function hold(pair) {
  for (const side of pair) {
    side.unpipe()
    side.pause()
  }
}
