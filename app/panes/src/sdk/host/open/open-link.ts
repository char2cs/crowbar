import { page } from '../../page-api.js'
import { refuse } from '../refusal.js'

const WEB_PROTOCOLS: readonly string[] = ['http:', 'https:']
const MAX_URL_LENGTH = 2048
const REFUSED = `openLink takes an http or https address of at most ${MAX_URL_LENGTH} characters.`

function webAddress(url: unknown): string | null {
  if (typeof url !== 'string' || !URL.canParse(url)) return null
  const { protocol, href } = new URL(url)
  const openable = WEB_PROTOCOLS.includes(protocol) && href.length <= MAX_URL_LENGTH
  return openable ? href : null
}

export function openLink(url: string): Promise<void> {
  const address = webAddress(url)
  if (!address) return refuse(REFUSED)
  return page().ask({ kind: 'shell.openExternal', url: address })
}
