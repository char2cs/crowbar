import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

export const SHELL_BOOTSTRAP_SOURCE = readFileSync(
  resolve(process.cwd(), '../desktop/crates/panehost/src/pane_host/slot/spawn/bootstrap.js'),
  'utf8',
)
