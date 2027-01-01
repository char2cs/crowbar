import { writeFileSync } from 'node:fs'
import { fits } from './fits.mjs'
import { nameOf, targetOf } from './target.mjs'

const PATIENCE = 20
const SWIPE_SPEED = 450
const EDGE = 2
export const REST = { settles: 'rest' }
export const STILL = { settles: 'still' }
const FAR = 0.8
const NEAR = 0.2

export const middleOf = ({ area }) => ({
  x: area.x + area.width / 2,
  y: area.y + area.height / 2,
})

export class Phone {
  constructor(link, warnings = new Set()) {
    this.link = link
    this.said = []
    this.warnings = warnings
  }

  async order(kind, name, fields, options, words) {
    this.said.push(words)
    const command = { [kind]: { _0: { [name]: fields } } }
    const answer = await this.link.send(command, {
      patience: PATIENCE,
      ...options,
    })
    for (const warning of answer.warnings ?? []) this.warnings.add(warning)
    if (answer.problem) throw new Error(`${words}: ${answer.problem}`)
    return answer
  }

  step(words) {
    this.said.push(`— ${words}`)
  }

  launch(...launchArguments) {
    const fields = { arguments: launchArguments }
    return this.order('app', 'launch', fields, { ...STILL, patience: 60 }, 'launch the app')
  }

  terminate() {
    return this.order('app', 'terminate', {}, STILL, 'end the app')
  }

  leave() {
    return this.order('app', 'leave', {}, STILL, 'go to the home screen')
  }

  comeBack(options = STILL) {
    return this.order('app', 'comeBack', {}, options, 'come back to the app')
  }

  turn(way, options = STILL) {
    return this.order('app', 'turn', { way }, options, `turn the device ${way}`)
  }

  answerAlert(label, options = STILL) {
    const words = `answer iOS with “${label}”`
    return this.order('app', 'answerAlert', { button: label }, options, words)
  }

  tap(target, options = STILL) {
    return this.touch('tap', target, {}, options)
  }

  tapTwice(target, options = STILL) {
    return this.touch('tapTwice', target, {}, options)
  }

  hold(target, seconds = 0.8, options = STILL) {
    return this.touch('hold', target, { seconds }, options)
  }

  touch(name, target, fields, options) {
    const words = `${name} on ${nameOf(target)}`
    return this.order('touch', name, { target: targetOf(target), ...fields }, options, words)
  }

  carry(target, end, options = STILL) {
    return this.touch('carry', target, { end }, options)
  }

  move(fingers, options = STILL) {
    const words = `move ${JSON.stringify(fingers)}`
    return this.order('touch', 'move', { fingers }, options, words)
  }

  type(text, options = STILL) {
    return this.order('keys', 'type', { text }, options, `type “${text}”`)
  }

  erase(count, options = STILL) {
    return this.order('keys', 'erase', { count }, options, `take ${count} letters back`)
  }

  press(key, holding = [], options = STILL) {
    const words = `press ${[...holding, key].join('+')}`
    return this.order('keys', 'press', { key, holding }, options, words)
  }

  async list() {
    return (await this.order('look', 'list', {}, STILL, 'look at the screen')).screen
  }

  async alerts() {
    return (await this.order('look', 'alerts', {}, STILL, 'look for a question of iOS')).screen
  }

  async read(target) {
    const fields = { target: targetOf(target) }
    const answer = await this.order('look', 'read', fields, STILL, `read ${nameOf(target)}`)
    return answer.screen.parts[0]
  }

  see(target, patience = PATIENCE) {
    return this.expect(target, 'there', patience)
  }

  seeGone(target, patience = PATIENCE) {
    return this.expect(target, 'gone', patience)
  }

  reads(text, patience = PATIENCE) {
    const words = `wait until “${text}” can be read`
    return this.order('look', 'expectText', { text }, { ...STILL, patience }, words)
  }

  expect(target, wish, patience) {
    const words = `wait until ${nameOf(target)} is ${wish}`
    const fields = { target: targetOf(target), wish }
    return this.order('look', 'expect', fields, { ...STILL, patience }, words)
  }

  async has(target) {
    return (await this.list()).parts.some((part) => fits(targetOf(target), part))
  }

  async picture(file) {
    const answer = await this.order('look', 'picture', {}, STILL, 'take a picture')
    writeFileSync(file, Buffer.from(answer.picture, 'base64'))
  }

  async slide(
    way,
    { from = 'middle', at = 0.5, share = 1, rests = 0, returns = false, ...options } = {},
  ) {
    const { area } = await this.list()
    const y = area.y + area.height * at
    const point = (across) => ({ x: area.x + area.width * across, y })
    const near = from === 'edge' ? { x: area.x + EDGE, y } : point(NEAR)
    const [start, end] = way === 'right' ? [near, point(FAR)] : [point(FAR), point(NEAR)]
    const last = { x: start.x + (end.x - start.x) * share, y, rests }
    const points = returns ? [start, last, { ...start, rests }] : [start, last]
    return this.move([{ speed: SWIPE_SPEED, points }], {
      ...STILL,
      ...options,
    })
  }

  async pull(way, { from, settles = 'still' } = {}) {
    const { area } = await this.list()
    const x = area.x + area.width / 2
    const high = from ?? area.y + area.height * 0.3
    const low = area.y + area.height * FAR
    const points = way === 'down' ? [high, low] : [low, high]
    const finger = {
      speed: SWIPE_SPEED,
      points: points.map((y) => ({ x, y })),
    }
    return this.move([finger], { settles })
  }
}
