import { writeFileSync } from 'node:fs'
import { until } from './wait.mjs'

const KEY_CODES = { Backspace: 8, Enter: 13 }

export class CdpDriver {
  constructor(ws, debugPort, targetId) {
    this.ws = ws
    this.debugPort = debugPort
    this.targetId = targetId
    this.next = 1
    this.pending = new Map()
    ws.addEventListener('message', (event) => {
      const message = JSON.parse(event.data)
      const waiter = this.pending.get(message.id)
      if (!waiter) return
      this.pending.delete(message.id)
      if (message.error) waiter.reject(new Error(message.error.message))
      else waiter.resolve(message.result)
    })
  }

  static async attach(debugPort, url) {
    const target = await until('Chrome to open the page', async () => {
      const res = await fetch(`http://127.0.0.1:${debugPort}/json/new?${encodeURIComponent(url)}`, {
        method: 'PUT',
      })
      return res.ok ? res.json() : null
    })
    const ws = new WebSocket(target.webSocketDebuggerUrl)
    await new Promise((resolve, reject) => {
      ws.addEventListener('open', resolve)
      ws.addEventListener('error', () => reject(new Error('CDP connect failed')))
    })
    return new CdpDriver(ws, debugPort, target.id)
  }

  send(method, params = {}) {
    const id = this.next++
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject })
      this.ws.send(JSON.stringify({ id, method, params }))
    })
  }

  close() {
    this.ws.close()
  }

  async closeTab() {
    await this.send('Page.navigate', { url: 'about:blank' })
    this.ws.close()
    await fetch(`http://127.0.0.1:${this.debugPort}/json/close/${this.targetId}`)
  }

  async eval(fn, arg) {
    const expression = `(${fn.toString()})(${JSON.stringify(arg ?? null)})`
    const res = await this.send('Runtime.evaluate', {
      expression,
      returnByValue: true,
    })
    if (res.exceptionDetails) {
      throw new Error(res.exceptionDetails.exception?.description ?? res.exceptionDetails.text)
    }
    return res.result.value ?? null
  }

  until(describe, fn, arg, options) {
    return until(describe, () => this.eval(fn, arg), options)
  }

  async press({ x, y }) {
    await this.send('Page.bringToFront')
    const at = { x, y, button: 'left', clickCount: 1 }
    await this.send('Input.dispatchMouseEvent', { ...at, type: 'mousePressed' })
    await this.send('Input.dispatchMouseEvent', { ...at, type: 'mouseReleased' })
  }

  async type(text) {
    await this.send('Input.insertText', { text })
  }

  async strike(key) {
    const windowsVirtualKeyCode = KEY_CODES[key]
    const text = key === 'Enter' ? '\r' : undefined
    const pressed = { key, code: key, windowsVirtualKeyCode, text }
    await this.send('Input.dispatchKeyEvent', { type: text ? 'keyDown' : 'rawKeyDown', ...pressed })
    await this.send('Input.dispatchKeyEvent', { type: 'keyUp', ...pressed, text: undefined })
  }

  async picture() {
    const { data } = await this.send('Page.captureScreenshot', { format: 'png' })
    return data
  }

  async screenshot(file) {
    writeFileSync(file, Buffer.from(await this.picture(), 'base64'))
  }
}
