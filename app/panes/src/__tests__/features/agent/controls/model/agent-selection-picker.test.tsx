import { act, cleanup, fireEvent, render, screen, within } from '@testing-library/react'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { enterSheetShell, leaveSheetShell } from '@/__tests__/__fixtures__/shell/sheet-shell'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

const setLevel = vi.hoisted(() => vi.fn().mockResolvedValue(undefined))
vi.mock('@/features/agent/api/chat/agent-chat-commands', () => ({
  setChatPermissionLevel: setLevel,
}))

const { AgentSelectionPicker } =
  await import('@/features/agent/controls/model/agent-selection-picker')
const { openModelPicker } = await import('@/features/agent/controls/model/model-picker-open')

const claude: AgentProvider = {
  id: 'claude',
  displayName: 'Claude',
  icon: '<svg></svg>',
  connected: true,
  enabled: true,
  mcpEnabled: true,
  modelSelect: true,
  effortSelect: true,
  models: ['sonnet', 'opus', 'haiku'],
  efforts: { sonnet: ['low', 'medium', 'high'], opus: ['low', 'medium', 'high', 'xhigh', 'max'] },
  compaction: false,
  hasTerminal: true,
  hotswap: false,
  terminalStartHere: false,
}

const codex: AgentProvider = {
  id: 'codex',
  displayName: 'Codex',
  icon: '<svg></svg>',
  connected: true,
  enabled: true,
  mcpEnabled: true,
  modelSelect: true,
  effortSelect: true,
  models: ['gpt-5.6-sol', 'gpt-5.6-luna'],
  efforts: { 'gpt-5.6-sol': ['low', 'medium', 'high', 'ultra'] },
  compaction: false,
  hasTerminal: true,
  hotswap: false,
  terminalStartHere: false,
}

type PickerProps = Parameters<typeof AgentSelectionPicker>[0]
const draw = (props: Partial<PickerProps> = {}) =>
  render(
    <AgentSelectionPicker
      provider={claude}
      providers={[claude, codex]}
      model="opus"
      effort="high"
      onSelectionChange={vi.fn()}
      {...props}
    />,
  )

function openMenu() {
  fireEvent.click(screen.getByRole('button', { name: /Agent:/ }))
}

describe('AgentSelectionPicker', () => {
  afterEach(() => {
    const trigger = screen.queryByRole('button', { name: /Agent:/ })
    if (trigger?.getAttribute('aria-expanded') === 'true') fireEvent.click(trigger)
  })

  it('renders nothing when no offered provider declares a model catalogue', () => {
    const noCatalogue: AgentProvider = { ...claude, modelSelect: false, models: [] }
    const { container } = draw({
      provider: noCatalogue,
      providers: [noCatalogue],
      model: '',
      effort: '',
    })
    expect(container).toBeEmptyDOMElement()
  })

  it('shows the current provider icon, model and effort on the trigger', () => {
    draw()
    const trigger = screen.getByRole('button', { name: /Agent:/ })
    expect(trigger).toHaveTextContent('opus')
    expect(trigger).toHaveTextContent('High')
  })

  it('names an unpicked model once, as a neutral label', () => {
    const blank = {
      providers: [claude],
      model: '',
      unsetLabel: 'Default',
      modelUnsetLabel: 'Model',
    }
    draw({ ...blank, effort: '' })
    const label = () => screen.getByRole('button', { name: /Agent:/ }).textContent
    expect(label()).toBe('Model')
    cleanup()
    draw({ ...blank, effort: 'low' })
    expect(label()).toBe('Model · Low')
  })

  it('groups models under their own provider section, one section per offered provider', () => {
    draw()
    openMenu()
    expect(screen.getByText('Claude')).toBeInTheDocument()
    expect(screen.getByText('Codex')).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'sonnet' })).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'gpt-5.6-sol' })).toBeInTheDocument()
  })

  it('picking a model on the SAME provider stages provider, model and effort together', () => {
    const onSelectionChange = vi.fn()
    draw({ onSelectionChange })
    openMenu()
    fireEvent.click(screen.getByRole('menuitem', { name: 'sonnet' }))

    expect(onSelectionChange).toHaveBeenCalledExactlyOnceWith('claude', 'sonnet', 'high')
  })

  it('picking a model whose declared efforts do not include the current one falls back to its own first level', () => {
    const onSelectionChange = vi.fn()
    draw({ effort: 'xhigh', onSelectionChange })
    openMenu()
    fireEvent.click(screen.getByRole('menuitem', { name: 'sonnet' }))

    expect(onSelectionChange).toHaveBeenCalledWith('claude', 'sonnet', 'low')
  })

  it('picking a model on a DIFFERENT provider only stages it — no live switch, nothing async', () => {
    const onSelectionChange = vi.fn()
    draw({ onSelectionChange })
    openMenu()
    fireEvent.click(screen.getByRole('menuitem', { name: 'gpt-5.6-sol' }))

    expect(onSelectionChange).toHaveBeenCalledWith('codex', 'gpt-5.6-sol', 'high')
  })

  it('typing a provider name surfaces every model under it', () => {
    draw()
    openMenu()
    fireEvent.change(screen.getByPlaceholderText(/Search models/), { target: { value: 'codex' } })

    expect(screen.getByText('Codex')).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'gpt-5.6-sol' })).toBeInTheDocument()
    expect(screen.getByRole('menuitem', { name: 'gpt-5.6-luna' })).toBeInTheDocument()
    expect(screen.queryByText('Claude')).not.toBeInTheDocument()
  })

  it('filters to matching models only when the query names no provider', () => {
    draw()
    openMenu()
    fireEvent.change(screen.getByPlaceholderText(/Search models/), { target: { value: 'haiku' } })

    expect(screen.getByRole('menuitem', { name: 'haiku' })).toBeInTheDocument()
    expect(screen.queryByRole('menuitem', { name: 'sonnet' })).not.toBeInTheDocument()
    expect(screen.queryByText('Codex')).not.toBeInTheDocument()
  })

  it.each([
    ['while composing', { isComposing: true }],
    ['that ends a composition in WebKit', { keyCode: 229 }],
  ])('leaves the Enter %s to the input method', (_, ime) => {
    const onSelectionChange = vi.fn()
    draw({ onSelectionChange })
    openMenu()
    const search = screen.getByPlaceholderText(/Search models/)
    fireEvent.keyDown(search, { key: 'Enter', ...ime })
    expect(onSelectionChange).not.toHaveBeenCalled()
    fireEvent.keyDown(search, { key: 'Enter' })
    expect(onSelectionChange).toHaveBeenCalledOnce()
  })

  it('renders the effort slider for the CURRENT model, not the whole provider', () => {
    draw({ provider: codex, model: 'gpt-5.6-sol' })
    openMenu()
    const slider = screen.getByRole('slider', { name: /Reasoning effort/ })
    const effortSection = slider.parentElement?.parentElement as HTMLElement
    expect(within(effortSection).getByText('Ultra')).toBeInTheDocument()
  })

  it('draws no thumb/fill for an effort the current model does not declare', () => {
    draw({ provider: codex, model: 'gpt-5.6-sol', effort: 'Default' })
    openMenu()
    const slider = screen.getByRole('slider', { name: /Reasoning effort/ })
    expect(slider).not.toHaveAttribute('aria-valuenow')
    expect(slider.querySelector('[data-slot="effort-thumb"]')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Low' })).toBeInTheDocument()
  })

  it("places the thumb on the model's stated default effort when none is chosen", () => {
    const onSelectionChange = vi.fn()
    const withDefault: AgentProvider = { ...codex, defaultEfforts: { 'gpt-5.6-sol': 'medium' } }
    draw({
      provider: withDefault,
      providers: [claude, withDefault],
      model: 'gpt-5.6-sol',
      effort: '',
      onSelectionChange,
    })
    openMenu()
    const slider = screen.getByRole('slider', { name: /Reasoning effort/ })
    expect(slider).toHaveAttribute('aria-valuenow', '1')
    expect(slider).toHaveAttribute('aria-valuetext', 'Medium (default)')
    fireEvent.keyDown(slider, { key: 'ArrowRight' })
    expect(onSelectionChange).toHaveBeenLastCalledWith('codex', 'gpt-5.6-sol', 'high')
  })

  it('is an actually-draggable slider, not just a click-to-jump bar', () => {
    const onSelectionChange = vi.fn()
    draw({ effort: 'low', onSelectionChange })
    openMenu()
    const slider = screen.getByRole('slider', { name: /Reasoning effort/ })
    slider.getBoundingClientRect = () =>
      ({ left: 0, right: 100, width: 100, top: 0, bottom: 0, height: 0 }) as DOMRect

    fireEvent.pointerDown(slider, { clientX: 0, pointerId: 1 })
    expect(onSelectionChange).toHaveBeenLastCalledWith('claude', 'opus', 'low')

    fireEvent.pointerMove(window, { clientX: 100, pointerId: 1 })
    expect(onSelectionChange).toHaveBeenLastCalledWith('claude', 'opus', 'max')

    fireEvent.pointerMove(window, { clientX: 50, pointerId: 1 })
    expect(onSelectionChange).toHaveBeenLastCalledWith('claude', 'opus', 'high')

    fireEvent.pointerUp(window, { pointerId: 1 })
    fireEvent.pointerMove(window, { clientX: 0, pointerId: 1 })
    expect(onSelectionChange).toHaveBeenLastCalledWith('claude', 'opus', 'high')
  })

  it('hides the effort slider entirely for a model with no declared levels', () => {
    draw({ provider: codex, model: 'gpt-5.6-luna', effort: '' })
    openMenu()
    expect(screen.queryByRole('slider')).not.toBeInTheDocument()
  })

  it('clicking an effort tick changes only the effort, keeping the model', () => {
    const onSelectionChange = vi.fn()
    draw({ onSelectionChange })
    openMenu()
    fireEvent.click(screen.getByRole('button', { name: 'Max' }))

    expect(onSelectionChange).toHaveBeenCalledWith('claude', 'opus', 'max')
  })

  it('marks the current model as picked (a checkmark) and no other row', () => {
    draw()
    openMenu()
    const opusRow = screen.getByRole('menuitem', { name: 'opus' })
    const sonnetRow = screen.getByRole('menuitem', { name: 'sonnet' })
    expect(opusRow.querySelector('svg')).toBeTruthy()
    expect(sonnetRow.querySelector('svg')).toBeNull()
  })

  it('shows nothing selected when model/effort are unset — the "unfired hook" state, not a bug', () => {
    draw({ model: '', effort: '' })
    const trigger = screen.getByRole('button', { name: /Agent:/ })
    expect(trigger).toHaveAccessibleName('Agent: Claude, model unset, effort unset')
    openMenu()
    for (const name of ['sonnet', 'opus', 'haiku']) {
      expect(screen.getByRole('menuitem', { name }).querySelector('svg')).toBeNull()
    }
  })

  it("finds the provider's own '' entry and draws the slider when no model is confirmed yet", () => {
    const withDefaultEfforts: AgentProvider = {
      ...claude,
      efforts: { ...claude.efforts, '': ['low', 'medium'] },
    }
    draw({
      provider: withDefaultEfforts,
      providers: [withDefaultEfforts, codex],
      model: '',
      effort: '',
    })
    openMenu()
    const slider = screen.getByRole('slider', { name: /Reasoning effort/ })
    const effortSection = slider.parentElement?.parentElement as HTMLElement
    expect(within(effortSection).getByText('Low')).toBeInTheDocument()
    expect(within(effortSection).getByText('Medium')).toBeInTheDocument()
  })

  it('renders no slider for an unconfirmed model when the provider declares no own-default entry', () => {
    draw({ model: '', effort: '' })
    openMenu()
    expect(screen.queryByRole('slider')).not.toBeInTheDocument()
  })

  it.each([
    { name: 'the agent while no model is known', props: {}, text: 'Claude' },
    { name: 'the reported model', props: { reportedModel: 'Sonnet' }, text: 'Sonnet' },
    { name: 'the picked model', props: { model: 'opus' }, text: 'opus · Default' },
  ])('names on a phone $name', ({ props, text }) => {
    setDevice('phone')
    draw({ model: '', effort: '', unsetLabel: 'Default', modelUnsetLabel: 'Model', ...props })
    expect(screen.getByTestId('agent-selection-picker')).toHaveTextContent(text)
    expect(screen.getByTestId('agent-selection-picker')).not.toHaveTextContent('Model')
    setDevice('computer')
  })

  it('names the provider-reported model, not the unset label, when nothing is explicitly picked', () => {
    draw({ model: '', effort: '', reportedModel: 'Claude Sonnet 4.5' })
    const trigger = screen.getByRole('button', { name: /Agent:/ })
    expect(trigger).toHaveTextContent('Claude Sonnet 4.5')
    expect(trigger).not.toHaveTextContent('(')
    expect(trigger).toHaveAccessibleName('Agent: Claude, model Claude Sonnet 4.5, effort unset')
  })

  it('an explicit model selection ignores a reported model entirely', () => {
    draw({ reportedModel: 'Claude Sonnet 4.5' })
    const trigger = screen.getByRole('button', { name: /Agent:/ })
    expect(trigger).toHaveTextContent('opus')
    expect(trigger).not.toHaveTextContent('Sonnet')
    expect(trigger).toHaveAccessibleName('Agent: Claude, model opus, effort high')
  })

  it("a reported model does not break the unset model's own efforts[''] slider or leak into a pick", () => {
    const withDefaultEfforts: AgentProvider = {
      ...claude,
      efforts: { ...claude.efforts, '': ['low', 'medium'] },
    }
    const onSelectionChange = vi.fn()
    draw({
      provider: withDefaultEfforts,
      providers: [withDefaultEfforts, codex],
      model: '',
      effort: '',
      reportedModel: 'Claude Sonnet 4.5',
      onSelectionChange,
    })
    openMenu()
    const slider = screen.getByRole('slider', { name: /Reasoning effort/ })
    const effortSection = slider.parentElement?.parentElement as HTMLElement
    expect(within(effortSection).getByText('Low')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: 'Medium' }))
    expect(onSelectionChange).toHaveBeenCalledWith('claude', '', 'medium')
  })

  it('lights the chip when told the way on is another model, and the menu not at all', () => {
    draw({ hot: true })
    expect(screen.getByRole('button', { name: /Agent:/ })).toHaveAttribute('data-hot', 'true')
    openMenu()
    expect(document.querySelector('[role="menu"] [data-hot]')).toBeNull()
  })

  it('opens from outside for its chat, as a notice’s Switch model does', () => {
    draw({ permission: { wsId: 'w1', chatId: 'c-open', levels: ['guarded'] } })
    act(() => openModelPicker('c-open'))
    expect(screen.getByRole('button', { name: /Agent:/ })).toHaveAttribute('aria-expanded', 'true')
    fireEvent.click(screen.getByRole('button', { name: /Agent:/ }))
  })

  describe('permission level for fingers', () => {
    const permission = {
      wsId: 'w1',
      chatId: 'c1',
      levels: ['guarded' as const, 'trusted' as const],
    }
    beforeEach(() => {
      resetChatStore()
      writeChat({ id: 'c1', permissionLevel: 'trusted' })
      setLevel.mockClear()
    })
    afterEach(() => {
      setDevice('computer')
    })

    it('stages a draft pick instead of writing it', () => {
      setDevice('phone')
      const onPick = vi.fn()
      const draft = { hostId: 'local', level: 'guarded' as const, onPick }
      draw({ permission: { wsId: 'w1', chatId: '', levels: ['guarded', 'trusted'], draft } })
      openMenu()
      fireEvent.click(screen.getByRole('menuitemradio', { name: 'Trusted' }))
      expect(onPick).toHaveBeenCalledWith('trusted')
      expect(setLevel).not.toHaveBeenCalled()
    })

    it('writes the level picked in its menu', () => {
      setDevice('phone')
      draw({ permission })
      openMenu()
      fireEvent.click(screen.getByRole('menuitemradio', { name: 'Guarded' }))
      expect(setLevel).toHaveBeenCalledWith('w1', 'c1', 'guarded')
    })

    it('offers none for a mouse, where the footer chip owns it', () => {
      draw({ permission })
      openMenu()
      expect(screen.queryByRole('menuitemradio')).not.toBeInTheDocument()
    })
  })
})

describe('AgentSelectionPicker where the shell draws the models', () => {
  afterEach(leaveSheetShell)

  it('is a plain button there, and one with a menu only where it opens a menu', () => {
    draw()
    expect(screen.getByRole('button', { name: /Agent:/ })).toHaveAttribute('aria-haspopup', 'menu')
    cleanup()

    enterSheetShell('models')
    draw()
    const button = screen.getByRole('button', { name: 'Agent: Claude, model opus, effort high' })
    expect(button).not.toHaveAttribute('aria-haspopup')
  })

  it('asks for the sheet when it is opened, and opens no menu of its own', async () => {
    const shell = enterSheetShell('models')
    draw()
    expect(shell.asked).toHaveLength(0)
    openMenu()

    expect(shell.wishOf('models')).toMatchObject({ provider: 'claude', model: 'opus' })
    expect(screen.queryByRole('textbox')).toBeNull()

    await shell.answer({ kind: 'closed' })
    expect(screen.getByRole('button', { name: /Agent:/ })).toHaveAttribute('aria-expanded', 'false')
  })
})
