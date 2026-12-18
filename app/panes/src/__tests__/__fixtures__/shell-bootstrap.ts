import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

export const SHELL_BOOTSTRAP_SOURCE = readFileSync(
  resolve(process.cwd(), '../desktop/crates/panehost/src/slot/bootstrap.js'),
  'utf8',
)
