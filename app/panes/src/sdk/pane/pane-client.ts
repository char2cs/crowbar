import { dialogEscape } from '../dialog/escape-dismissal.js'
import { fitDisplayText, fitTitle } from '../layout/fit-title.js'
import { AnswerParts } from './answer-parts.js'
import type { LifecycleMessage } from './lifecycle-message.js'
import type { PaneChannel } from './pane-channel.js'
import type { PaneFrame } from './pane-frame.js'
import type { PaneParams } from './pane-params.js'
import type { OpenTarget } from '../payload/open-target.js'
import type { PanelContext } from '../payload/panel-context.js'
import type { ModalBusy } from '../dialog/modal-busy.js'
import type { ModalResult } from '../dialog/modal-result.js'
import type { RpcAnswer } from '../payload/rpc/rpc-answer.js'
import type { PaneToast } from '../toast/pane-toast.js'
import type { SettingValues } from '../payload/setting-values.js'
import type { ShellFrame } from '../shell/shell-frame.js'
import type { ThemeTokens } from '../theme/theme-tokens.js'
import type { Breakpoint } from '../layout/breakpoint.js'
import type { FileDrop } from '../payload/file-drop.js'
import type { PairedHost } from '../payload/paired-host.js'
import type { WindowHeader } from '../layout/window-header.js'
import type { ShellPart } from '../around/shell-part.js'
import type { Surroundings } from '../around/surroundings.js'
import type { VisibleHeight } from '../around/visible-height.js'
import type { WishAnswer } from '../wish/answer/wish-answer.js'
import type { OpenWish } from '../wish/open-wish.js'
import { OpenWishes } from '../wish/open-wishes.js'
import type { Wish } from '../wish/wish.js'
import {
  MAX_STATE_BYTES,
  REQUEST_TIMEOUT_MS,
  SDK_MAJOR,
  SDK_VERSION,
  SETTINGS_FRAME_VERSION,
} from '../sdk-limits.js'
import { PaneRequestError } from './pane-request-error.js'
import type { SlotAttachmentType } from '../slot/slot-attachment-type.js'
import type { SlotComposerAttach } from '../slot/slot-composer-attach.js'
import type { SlotBlockRenderer } from '../slot/feed/slot-block-renderer.js'
import type { SlotChip } from '../slot/slot-chip.js'
import type { SlotComposerAction } from '../slot/slot-composer-action.js'
import { SlotFeed } from '../slot/feed/slot-feed.js'
import { StateFeed } from '../slot/feed/state-feed.js'
import type { SlotFooter } from '../slot/footer/slot-footer.js'
import type { SlotFooterState } from '../slot/footer/slot-footer-state.js'
import type { SlotNotice } from '../slot/footer/slot-notice.js'

type Listener<T> = (value: T) => void

interface Pending {
  resolve(value: unknown): void
  reject(error: unknown): void
}

interface EventSubscription {
  id: number
  listeners: Set<Listener<unknown>>
}

function settleWith(
  timer: ReturnType<typeof setTimeout>,
  settle: (value: unknown) => void,
): (value: unknown) => void {
  return (value) => {
    clearTimeout(timer)
    settle(value)
  }
}

function settling(timer: ReturnType<typeof setTimeout>, pending: Pending): Pending {
  return {
    resolve: settleWith(timer, pending.resolve),
    reject: settleWith(timer, pending.reject),
  }
}

const encoder = new TextEncoder()

function leaveFieldPressedOutside(): void {
  const field = document.activeElement
  if (field instanceof HTMLElement && field.dataset.blurOnShellPress !== undefined) field.blur()
}

const NO_PANEL_CONTEXT: PanelContext = Object.freeze({})

const NO_SETTINGS: SettingValues = Object.freeze({})

type DocumentTextListener = (text: string, revision: number) => void

export class PaneClient {
  private nextId = 1
  private readonly pending = new Map<number, Pending>()
  private readonly parts = new AnswerParts()
  private readonly lifecycle = new Set<Listener<LifecycleMessage>>()
  private readonly themes = new StateFeed<ThemeTokens>()
  private readonly breakpoints = new StateFeed<Breakpoint[]>()
  private readonly chatZooms = new StateFeed<number>()
  private readonly saves = new Set<() => void>()
  private readonly shellSettings = new StateFeed<SettingValues>()
  private readonly pairedHosts = new StateFeed<PairedHost[]>()
  private readonly agentChanges = new Set<() => void>()
  private readonly events = new Map<string, EventSubscription>()
  private readonly documentTexts = new Set<DocumentTextListener>()
  private readonly fileDrops = new Set<Listener<FileDrop>>()
  private readonly windowHeaders = new Set<Listener<WindowHeader>>()
  private readonly shellParts = new StateFeed<ShellPart[]>()
  private readonly surroundings = new StateFeed<Surroundings>()
  private readonly visibleHeights = new StateFeed<VisibleHeight>()
  private readonly wishes = new OpenWishes((frame) => this.send(frame))
  private readonly panelContexts = new StateFeed<PanelContext>()
  private readonly chips = new SlotFeed<SlotChip[]>([])
  private readonly notices = new SlotFeed<SlotNotice[]>([])
  private readonly footers = new SlotFeed<SlotFooter[]>([])
  private readonly footerStates = new SlotFeed<SlotFooterState>({
    waiting: [],
    didNotAnswer: [],
  })
  private readonly composerActions = new SlotFeed<SlotComposerAction[]>([])
  private readonly attachmentTypes = new SlotFeed<SlotAttachmentType[]>([])
  private readonly blockRenderers = new SlotFeed<SlotBlockRenderer[]>([])
  private readonly composerAttaches = new Set<Listener<SlotComposerAttach>>()
  private currentParams: PaneParams = {}
  private dismissHandler: (() => boolean | Promise<boolean>) | null = null

  private readonly joinDialog = dialogEscape(() => this.askToDismiss())

  constructor(
    private readonly channel: PaneChannel,
    readonly typeId: string,
  ) {
    channel.onmessage = (text) => this.receive(text)
  }

  register(): void {
    this.send({ kind: 'pane.register', typeId: this.typeId, sdkVersion: SDK_VERSION })
  }

  onLifecycle(listener: Listener<LifecycleMessage>): () => void {
    return this.listen(this.lifecycle, listener)
  }

  onTheme(listener: Listener<ThemeTokens>): () => void {
    return this.themes.subscribe(listener)
  }

  onBreakpoints(listener: Listener<Breakpoint[]>): () => void {
    return this.breakpoints.subscribe(listener)
  }

  onChatZoom(listener: Listener<number>): () => void {
    return this.chatZooms.subscribe(listener)
  }

  onSettings(listener: Listener<SettingValues>): () => void {
    return this.shellSettings.subscribe(listener)
  }

  onHosts(listener: Listener<PairedHost[]>): () => void {
    return this.pairedHosts.subscribe(listener)
  }

  onAgentsChanged(listener: () => void): () => void {
    return this.listen(this.agentChanges, listener)
  }

  onSave(listener: () => void): () => void {
    return this.listen(this.saves, listener)
  }

  onDocumentText(listener: DocumentTextListener): () => void {
    return this.listen(this.documentTexts, listener)
  }

  threadChips(): SlotChip[] {
    return this.chips.current()
  }

  onThreadChips(listener: Listener<SlotChip[]>): () => void {
    return this.chips.subscribe(listener)
  }

  threadNotices(): SlotNotice[] {
    return this.notices.current()
  }

  onThreadNotices(listener: Listener<SlotNotice[]>): () => void {
    return this.notices.subscribe(listener)
  }

  newThreadFooters(): SlotFooter[] {
    return this.footers.current()
  }

  onNewThreadFooters(listener: Listener<SlotFooter[]>): () => void {
    return this.footers.subscribe(listener)
  }

  newThreadFooterState(): SlotFooterState {
    return this.footerStates.current()
  }

  onNewThreadFooterState(listener: Listener<SlotFooterState>): () => void {
    return this.footerStates.subscribe(listener)
  }

  composerActionItems(): SlotComposerAction[] {
    return this.composerActions.current()
  }

  onComposerActions(listener: Listener<SlotComposerAction[]>): () => void {
    return this.composerActions.subscribe(listener)
  }

  attachmentTypeItems(): SlotAttachmentType[] {
    return this.attachmentTypes.current()
  }

  onAttachmentTypes(listener: Listener<SlotAttachmentType[]>): () => void {
    return this.attachmentTypes.subscribe(listener)
  }

  blockRendererItems(): SlotBlockRenderer[] {
    return this.blockRenderers.current()
  }

  onBlockRenderers(listener: Listener<SlotBlockRenderer[]>): () => void {
    return this.blockRenderers.subscribe(listener)
  }

  onComposerAttach(listener: Listener<SlotComposerAttach>): () => void {
    return this.listen(this.composerAttaches, listener)
  }

  retryNewThreadFooter(): void {
    this.send({ kind: 'slot.new-thread.footer.retry' })
  }

  slotAction(extensionId: string, action: string, params: Record<string, string> = {}): void {
    this.send({ kind: 'slot.action', extensionId, action, params })
  }

  panelContext(): PanelContext {
    return this.panelContexts.current() ?? NO_PANEL_CONTEXT
  }

  askPanelContext(): void {
    this.send({ kind: 'panel.context' })
  }

  onPanelContext(listener: Listener<PanelContext>): () => void {
    return this.panelContexts.subscribe(listener)
  }

  onFilesDropped(listener: Listener<FileDrop>): () => void {
    return this.listen(this.fileDrops, listener)
  }

  onWindowHeader(listener: Listener<WindowHeader>): () => void {
    return this.listen(this.windowHeaders, listener)
  }

  onShellDraws(listener: Listener<ShellPart[]>): () => void {
    return this.shellParts.subscribe(listener)
  }

  onSurroundings(listener: Listener<Surroundings>): () => void {
    return this.surroundings.subscribe(listener)
  }

  onVisibleHeight(listener: Listener<VisibleHeight>): () => void {
    return this.visibleHeights.subscribe(listener)
  }

  wish(wish: Wish, onAnswer: Listener<WishAnswer>): OpenWish {
    return this.wishes.show(this.nextId++, wish, onAnswer)
  }

  moveWindow(): void {
    this.send({ kind: 'window.move' })
  }

  closeWindow(): void {
    this.send({ kind: 'window.close' })
  }

  params(): PaneParams {
    return this.currentParams
  }

  settings(): SettingValues {
    return this.shellSettings.current() ?? NO_SETTINGS
  }

  closeModal(result?: ModalResult): void {
    this.send(result === undefined ? { kind: 'modal.close' } : { kind: 'modal.close', result })
  }

  setModalBusy(busy: ModalBusy): void {
    this.send({ kind: 'modal.setBusy', busy })
  }

  setModalTitle(title: string): void {
    this.send({ kind: 'modal.setTitle', title: fitTitle(title) })
  }

  onDismissRequest(handler: () => boolean | Promise<boolean>): void {
    this.dismissHandler = handler
    this.send({ kind: 'modal.onDismissRequest' })
  }

  editDocument(text: string, revision: number): void {
    this.send({ kind: 'document.edit', text, revision })
  }

  showSource(): void {
    this.send({ kind: 'document.showSource' })
  }

  saveDocument(): void {
    this.send({ kind: 'document.save' })
  }

  markDirty(): void {
    this.send({ kind: 'pane.setDirty', dirty: true })
  }

  markClean(): void {
    this.send({ kind: 'pane.setDirty', dirty: false })
  }

  setTitle(title: string): void {
    this.send({ kind: 'pane.setTitle', title: fitTitle(title) })
  }

  setParams(params: PaneParams): void {
    this.send({ kind: 'pane.setParams', params })
  }

  setHeight(height: number): void {
    this.send({ kind: 'pane.setHeight', height })
  }

  setState(state: unknown): void {
    const size = encoder.encode(JSON.stringify(state)).length
    if (size > MAX_STATE_BYTES) {
      throw new RangeError(`pane state is ${size} bytes; the limit is ${MAX_STATE_BYTES}`)
    }
    this.send({ kind: 'pane.setState', state })
  }

  showToast(toast: PaneToast): void {
    const { description, ...rest } = toast
    const title = fitDisplayText(toast.title)
    const detail = description === undefined ? {} : { description: fitDisplayText(description) }
    this.send({ kind: 'shell.toast', ...rest, key: fitDisplayText(toast.key), title, ...detail })
  }

  closeToast(key: string): void {
    this.send({ kind: 'shell.toastClose', key: fitDisplayText(key) })
  }

  refuseOpen({ title, message }: { title: string; message: string }): void {
    if (!message) return this.send({ kind: 'pane.openRefused', message: fitDisplayText(title) })
    this.send({
      kind: 'pane.openRefused',
      title: fitDisplayText(title),
      message: fitDisplayText(message),
    })
  }

  open(typeId: string, params: PaneParams, target?: OpenTarget): void {
    this.send({ kind: 'pane.open', typeId, params, ...target })
  }

  runCommand(command: string): void {
    this.send({ kind: 'command.run', command })
  }

  request(method: string, params: unknown = null): Promise<unknown> {
    return this.call((id) => ({ kind: 'request', id, method, params }))
  }

  setSetting(key: string, value: unknown): void {
    this.send({ kind: 'settings.set', version: SETTINGS_FRAME_VERSION, key, value })
  }

  subscribe(event: string, listener: Listener<unknown>): () => void {
    const held = this.events.get(event) ?? this.openSubscription(event)
    held.listeners.add(listener)
    return () => this.release(event, held, listener)
  }

  private send(frame: PaneFrame): void {
    this.channel.post(JSON.stringify({ sdk: SDK_MAJOR, ...frame }))
  }

  private call(frame: (id: number) => PaneFrame): Promise<unknown> {
    return new Promise((resolve, reject) => {
      const id = this.nextId++
      const timer = setTimeout(() => this.expire(id, reject), REQUEST_TIMEOUT_MS)
      this.pending.set(id, settling(timer, { resolve, reject }))
      this.send(frame(id))
    })
  }

  private expire(id: number, reject: (error: unknown) => void): void {
    this.pending.delete(id)
    reject(new PaneRequestError({ code: 'Timeout', message: 'the shell did not answer in time' }))
  }

  private listen<F>(listeners: Set<F>, listener: F): () => void {
    listeners.add(listener)
    return () => void listeners.delete(listener)
  }

  private openSubscription(event: string): EventSubscription {
    const held = { id: this.nextId++, listeners: new Set<Listener<unknown>>() }
    this.events.set(event, held)
    this.send({ kind: 'subscribe', id: held.id, event })
    return held
  }

  private release(event: string, held: EventSubscription, listener: Listener<unknown>): void {
    held.listeners.delete(listener)
    const stillWanted = held.listeners.size > 0 || this.events.get(event) !== held
    if (stillWanted) return
    this.events.delete(event)
    this.send({ kind: 'unsubscribe', id: held.id })
  }

  private receive(text: string): void {
    let frame: ShellFrame
    try {
      frame = JSON.parse(text) as ShellFrame
    } catch (error) {
      console.error('crowbar: unreadable frame', error)
      return
    }
    this.dispatch(frame)
  }

  private dispatch(frame: ShellFrame): void {
    if (frame.kind === 'lifecycle') {
      this.currentParams = frame.params
      if (frame.event === 'mount') this.joinDialog(frame.paneId)
      this.lifecycle.forEach((listener) => listener(frame))
    }
    if (frame.kind === 'modal.dismissRequest') this.answerDismissal()
    if (frame.kind === 'response') this.answer(frame)
    if (frame.kind === 'response.part') this.answer(this.parts.join(frame))
    if (frame.kind === 'extension.event') {
      this.events.get(frame.name)?.listeners.forEach((listener) => listener(frame.payload))
    }
    if (frame.kind === 'protocol.error')
      console.error('crowbar: the shell refused a frame', frame.message)
    if (frame.kind === 'pane.save') this.saves.forEach((listener) => listener())
    if (frame.kind === 'shell.pressed') leaveFieldPressedOutside()
    if (frame.kind === 'theme') this.themes.set(frame.tokens)
    if (frame.kind === 'breakpoints') this.breakpoints.set(frame.cleared)
    if (frame.kind === 'chat.zoom') this.chatZooms.set(frame.percent)
    if (frame.kind === 'document.text')
      this.documentTexts.forEach((listener) => listener(frame.text, frame.revision))
    if (frame.kind === 'files.dropped') {
      const { paths, x, y } = frame
      this.fileDrops.forEach((listener) => listener({ paths, x, y }))
    }
    if (frame.kind === 'panel.context' || frame.kind === 'panel.contextChange') {
      const { threadId, folderId } = frame
      this.panelContexts.set({ threadId, folderId })
    }
    if (frame.kind === 'window.header') {
      const { inset, height, close } = frame
      this.windowHeaders.forEach((listener) => listener({ inset, height, close }))
    }
    this.dispatchSlot(frame)
    this.dispatchAround(frame)
    if (frame.kind === 'agents.changed') this.agentChanges.forEach((listener) => listener())
    if (frame.kind === 'settings' && frame.version === SETTINGS_FRAME_VERSION) {
      this.shellSettings.set(frame.values)
    }
  }

  private dispatchAround(frame: ShellFrame): void {
    if (frame.kind === 'hosts') this.pairedHosts.set(frame.hosts)
    if (frame.kind === 'shell.draws') this.shellParts.set(frame.parts)
    if (frame.kind === 'surroundings') {
      const { safeArea, traits } = frame
      this.surroundings.set({ safeArea, traits })
    }
    if (frame.kind === 'visible.height') {
      const { height, duration, keyboard } = frame
      this.visibleHeights.set({ height, duration, keyboard })
    }
    if (frame.kind === 'sheet.answer') this.wishes.answer(frame.id, frame.answer)
  }

  private dispatchSlot(frame: ShellFrame): void {
    if (frame.kind === 'slot.thread-header.chips') this.chips.set(frame.items)
    if (frame.kind === 'slot.thread.notices') this.notices.set(frame.items)
    if (frame.kind === 'slot.new-thread.footer') this.footers.set(frame.items)
    if (frame.kind === 'slot.composer.actions') this.composerActions.set(frame.items)
    if (frame.kind === 'slot.attachment-types') this.attachmentTypes.set(frame.items)
    if (frame.kind === 'slot.block-renderers') this.blockRenderers.set(frame.items)
    if (frame.kind === 'slot.composer.attach') {
      const { typeId, blobKey } = frame
      this.composerAttaches.forEach((listener) => listener({ typeId, blobKey }))
    }
    if (frame.kind === 'slot.new-thread.footer.state') {
      const { waiting, didNotAnswer } = frame
      this.footerStates.set({ waiting, didNotAnswer })
    }
  }

  private askToDismiss(): void {
    if (this.dismissHandler) return this.answerDismissal()
    this.closeModal()
  }

  private answerDismissal(): void {
    const handler = this.dismissHandler
    if (!handler) return
    Promise.resolve()
      .then(handler)
      .then(
        (close) => this.send({ kind: 'modal.dismissAnswer', close }),
        () => this.send({ kind: 'modal.dismissAnswer', close: true }),
      )
  }

  private answer(answer: RpcAnswer | null): void {
    const waiter = answer && this.pending.get(answer.id)
    if (!waiter) return
    this.pending.delete(answer.id)
    if (!answer.error) {
      waiter.resolve(answer.result)
      return
    }
    waiter.reject(new PaneRequestError(answer.error))
  }
}
