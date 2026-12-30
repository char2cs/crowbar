import { PaneClient } from './pane/pane-client.js'
import type { PaneParams } from './pane/pane-params.js'
import { PaneRequestError } from './pane/pane-request-error.js'
import { shellChannel } from './shell/shell-channel.js'
import type { FlowName } from './host/flow-name.js'
import type { NewThreadRequest } from './host/new-thread-request.js'
import { MAX_STATE_BYTES } from './sdk-limits.js'

const INVALID_PARAMS = 'InvalidParams'
const WEB_PROTOCOLS: readonly string[] = ['http:', 'https:']
const MAX_URL_LENGTH = 2048

const NOT_A_PATH = "openFile takes a path below the Space's root, such as src/main.go."
const NOT_AN_ADDRESS = `openLink takes an http or https address of at most ${MAX_URL_LENGTH} characters.`
const NOT_AN_OBJECT = 'newThread takes an object with folderId, flow and text.'
const NOT_A_ROW = 'newThread takes folderId as the id of a row.'
const NOT_A_FLOW = 'newThread takes flow as the id of one of your flows.'
const NOT_A_TEXT = `newThread takes text as text of at most ${MAX_STATE_BYTES} bytes.`

const shared: { client: PaneClient | null } = { client: null }

export function page(): PaneClient {
  if (shared.client) return shared.client
  const channel = shellChannel()
  if (!channel) throw new Error('crowbar: this page is not hosted by the shell')
  const typeId = new URLSearchParams(window.location.search).get('t') ?? ''
  shared.client = new PaneClient(channel, typeId)
  return shared.client
}

export function request(method: string, params?: unknown): Promise<unknown> {
  return page().request(method, params)
}

function ownExtension(): string {
  const [, extensionId] = page().typeId.split('.')
  return extensionId
}

export function open(tabId: string, params: PaneParams): void {
  page().open(`ext.${ownExtension()}.${tabId}`, params)
}

function sameParams(held: PaneParams, told: PaneParams): boolean {
  const names = Object.keys(told)
  const sameSize = Object.keys(held).length === names.length
  return sameSize && names.every((name) => held[name] === told[name])
}

export function onParams(listener: (params: PaneParams) => void): () => void {
  let known: PaneParams | undefined
  return page().followParams((params) => {
    const before = known
    known = params
    if (before && !sameParams(before, params)) listener(params)
  })
}

function refuse(message: string): Promise<never> {
  return Promise.reject(new PaneRequestError({ code: INVALID_PARAMS, message }))
}

function isText(value: unknown): value is string {
  return typeof value === 'string'
}

function isFilled(value: unknown): value is string {
  return isText(value) && value.trim() !== ''
}

function isBelowRoot(path: unknown): boolean {
  if (!isFilled(path) || path.startsWith('/')) return false
  return !path.split('/').includes('..')
}

export function openFile(path: string): Promise<void> {
  if (!isBelowRoot(path)) return refuse(NOT_A_PATH)
  return page().ask({ kind: 'shell.openFile', path })
}

export function openRow(folderId: string): Promise<void> {
  if (!isFilled(folderId)) return refuse('openRow takes the id of a row.')
  return page().ask({ kind: 'shell.openRow', folderId })
}

export function openThread(threadId: string): Promise<void> {
  if (!isFilled(threadId)) return refuse('openThread takes the id of a thread.')
  return page().ask({ kind: 'shell.openThread', threadId })
}

export function openSettings(): Promise<void> {
  return page().ask({ kind: 'shell.openSettings' })
}

function webAddress(url: unknown): string | null {
  if (!isText(url) || !URL.canParse(url)) return null
  const { protocol, href } = new URL(url)
  const openable = WEB_PROTOCOLS.includes(protocol) && href.length <= MAX_URL_LENGTH
  return openable ? href : null
}

export function openLink(url: string): Promise<void> {
  const address = webAddress(url)
  if (!address) return refuse(NOT_AN_ADDRESS)
  return page().ask({ kind: 'shell.openExternal', url: address })
}

function fitsInPane(text: unknown): boolean {
  if (!isText(text)) return false
  return new TextEncoder().encode(JSON.stringify({ text })).length <= MAX_STATE_BYTES
}

function problemOf(asked: NewThreadRequest): string | null {
  if (typeof asked !== 'object' || asked === null) return NOT_AN_OBJECT
  const { folderId, flow, text } = asked
  if (folderId !== undefined && !isFilled(folderId)) return NOT_A_ROW
  if (flow !== undefined && !isFilled(flow)) return NOT_A_FLOW
  if (text !== undefined && !fitsInPane(text)) return NOT_A_TEXT
  return null
}

function ownFlow(id: string): FlowName {
  return { ext: ownExtension(), id }
}

export function newThread(asked: NewThreadRequest = {}): Promise<void> {
  const problem = problemOf(asked)
  if (problem) return refuse(problem)
  const { folderId, flow, text } = asked
  const named = flow === undefined ? undefined : ownFlow(flow)
  return page().ask({ kind: 'shell.newThread', folderId, flow: named, text })
}
