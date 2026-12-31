import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { dirname } from 'node:path'
import { git } from '../../lib/repository.mjs'
import { hear, makeEar } from './ear.mjs'

const asItIs = (words) => words

export class ThisMachine {
  constructor(inside = asItIs) {
    this.inside = inside
  }

  async makeFolder(path) {
    mkdirSync(path, { recursive: true })
  }

  async write(path, text) {
    mkdirSync(dirname(path), { recursive: true })
    writeFileSync(path, text)
  }

  async read(path) {
    return readFileSync(path, 'utf8')
  }

  async git(folder, ...args) {
    return git(folder, ...args)
  }

  makeEar(path) {
    return makeEar(this.inside, path)
  }

  hear(path) {
    return hear(this.inside, path)
  }
}
