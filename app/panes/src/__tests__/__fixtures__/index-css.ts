import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

export const INDEX_CSS = readFileSync(resolve(process.cwd(), 'src/index.css'), 'utf8')
