import { useId, useRef, useState, type RefObject } from 'react'
import { Button } from '@/components/ui/button/button'
import { Dialog } from '@/components/ui/dialog/dialog'
import { DialogFooter } from '@/components/ui/dialog/dialog-footer'
import { DialogHeader } from '@/components/ui/dialog/dialog-header'
import { DialogContent } from '@/components/ui/dialog/dialog-content'
import { DialogTitle } from '@/components/ui/dialog/dialog-title'
import { Input } from '@/components/ui/input/input'
import { Label } from '@/components/ui/input/label'
import { OtpField } from '@/components/ui/otp-field/otp-field'
import { OtpFieldInput } from '@/components/ui/otp-field/otp-field-input'
import { OtpFieldSeparator } from '@/components/ui/otp-field/otp-field-separator'
import { DEFAULT_PORT } from '@/features/hosts/lib/transport/endpoint'
import {
  CODE_LENGTH,
  CODE_PATTERN,
  CODE_SHAPE_NOTICE,
  usePairingFlow,
} from '@/features/hosts/hooks/use-pairing-flow'
import type { PairingFlow } from '@/features/hosts/types/pairing/pairing-flow'
import type { PairingPending } from '@/features/hosts/types/pairing/pairing-pending'
import { PAIRING_STAGE } from '@/features/hosts/types/pairing/pairing-stage'
import { LITERAL_TEXT } from '@/lib/interaction/literal-text'

interface AddHostDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onPaired?: (hostId: string) => void
}

const HINT_TEXT = 'text-[length:calc(12px*var(--app-ui-scale))] text-muted-foreground'
const FIELD_GROUP = 'space-y-2'
const LEAD_TEXT = 'text-sm text-muted-foreground'
const BUTTON_TYPE = 'button'
const MAX_NAME_LENGTH = 64
const EXAMPLE_PORT = 4000

const focusOnMount = (element: HTMLElement | null) => element?.focus()

const toAsciiDigits = (value: string) => value.normalize('NFKC').replace(/\D/g, '')

function holdWhileComposing(
  event: React.SyntheticEvent<HTMLDivElement, InputEvent | KeyboardEvent>,
) {
  if (event.nativeEvent.isComposing) event.stopPropagation()
}
const replayCommittedText = (event: React.CompositionEvent<HTMLDivElement>) =>
  event.target.dispatchEvent(new Event('input', { bubbles: true }))

export function AddHostDialog({ open, onOpenChange, onPaired }: AddHostDialogProps) {
  const [pending, setPending] = useState<PairingPending>(null)

  function handleOpenChange(next: boolean) {
    if (!next && pending) return
    onOpenChange(next)
  }

  function handlePaired(hostId: string) {
    onOpenChange(false)
    onPaired?.(hostId)
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="max-w-md">
        <DialogHeader>
          <DialogTitle>Add remote host</DialogTitle>
        </DialogHeader>
        <AddHostForm
          pending={pending}
          onPendingChange={setPending}
          onCancel={() => handleOpenChange(false)}
          onPaired={handlePaired}
        />
      </DialogContent>
    </Dialog>
  )
}

interface AddHostFormProps {
  pending: PairingPending
  onPendingChange: (pending: PairingPending) => void
  onCancel: () => void
  onPaired: (hostId: string) => void
}

function StepError({ error }: { error: string | null }) {
  if (!error) return null
  return (
    <p role="alert" className="text-[length:calc(12px*var(--app-ui-scale))] text-destructive">
      {error}
    </p>
  )
}

function StepBackButton({
  label,
  disabled,
  onClick,
}: {
  label: string
  disabled?: boolean
  onClick: () => void
}) {
  return (
    <Button variant="ghost" type={BUTTON_TYPE} disabled={disabled} onClick={onClick}>
      {label}
    </Button>
  )
}

function NameField({ flow, disabled }: { flow: PairingFlow; disabled: boolean }) {
  return (
    <div className={FIELD_GROUP}>
      <Label htmlFor="add-host-name">Name</Label>
      <Input
        {...LITERAL_TEXT}
        id="add-host-name"
        value={flow.name}
        onChange={(e) => flow.setName(e.target.value)}
        placeholder="homelab"
        maxLength={MAX_NAME_LENGTH}
        disabled={disabled}
      />
    </div>
  )
}

function AddressField({ flow, disabled }: { flow: PairingFlow; disabled: boolean }) {
  const addressHintId = useId()
  return (
    <div className={FIELD_GROUP}>
      <Label htmlFor="add-host-address">Address</Label>
      <Input
        id="add-host-address"
        value={flow.address}
        onChange={(e) => flow.setAddress(e.target.value)}
        placeholder="homelab.example.com or 1.2.3.4"
        aria-describedby={addressHintId}
        autoCapitalize="off"
        autoCorrect="off"
        spellCheck={false}
        className="font-mono text-[length:calc(12px*var(--app-ui-scale))]"
        disabled={disabled}
      />
      <p id={addressHintId} className={HINT_TEXT}>
        Uses port {DEFAULT_PORT} unless you add one, like :{EXAMPLE_PORT}.
      </p>
    </div>
  )
}

function AddressStep({
  flow,
  probing,
  onCancel,
}: {
  flow: PairingFlow
  probing: boolean
  onCancel: () => void
}) {
  function handleProbe(e: React.FormEvent) {
    e.preventDefault()
    void flow.submitAddress()
  }

  const incomplete = !flow.name.trim() || !flow.address.trim()
  return (
    <form onSubmit={handleProbe}>
      <div className="space-y-5 px-6 py-5">
        <p className={LEAD_TEXT}>
          On the host, open Settings → Devices and tap Add a device, or run crowbar pair: either
          shows the address, fingerprint and code you’ll need.
        </p>
        <NameField flow={flow} disabled={probing} />
        <AddressField flow={flow} disabled={probing} />
        <StepError error={flow.error} />
      </div>
      <DialogFooter>
        <StepBackButton label="Cancel" disabled={probing} onClick={onCancel} />
        <Button type="submit" disabled={incomplete || probing}>
          {probing ? 'Connecting…' : 'Continue'}
        </Button>
      </DialogFooter>
    </form>
  )
}

function FingerprintStep({ flow }: { flow: PairingFlow }) {
  const promptId = useId()
  const fingerprintId = useId()
  return (
    <div>
      <div className="space-y-3 px-6 py-5">
        <p id={promptId} className={LEAD_TEXT}>
          Confirm this matches the fingerprint shown on that host:
        </p>
        <div
          ref={focusOnMount}
          id={fingerprintId}
          role="group"
          tabIndex={-1}
          aria-labelledby={`${promptId} ${fingerprintId}`}
          className="break-all rounded-lg border bg-muted/50 px-3 py-2 font-mono text-[length:calc(12px*var(--app-ui-scale))]"
          data-selectable
        >
          {flow.fingerprint}
        </div>
        <StepError error={flow.error} />
      </div>
      <DialogFooter>
        <StepBackButton label="Back" onClick={flow.back} />
        <Button type={BUTTON_TYPE} onClick={flow.confirmFingerprint}>
          Confirm fingerprint
        </Button>
      </DialogFooter>
    </div>
  )
}

function codeSlotsOf(field: HTMLDivElement | null) {
  return Array.from(field?.querySelectorAll('input') ?? [])
}

function CodeSlots({ hintId }: { hintId: string }) {
  return (
    <>
      <OtpFieldInput autoFocus aria-describedby={hintId} />
      <OtpFieldInput aria-label="Character 2 of 6" aria-describedby={hintId} />
      <OtpFieldInput aria-label="Character 3 of 6" aria-describedby={hintId} />
      <OtpFieldSeparator />
      <OtpFieldInput aria-label="Character 4 of 6" aria-describedby={hintId} />
      <OtpFieldInput aria-label="Character 5 of 6" aria-describedby={hintId} />
      <OtpFieldInput aria-label="Character 6 of 6" aria-describedby={hintId} />
    </>
  )
}

function CodeHint({ hintId, turnedAway }: { hintId: string; turnedAway: boolean }) {
  return (
    <div className="text-[length:calc(12px*var(--app-ui-scale))]">
      <p id={hintId} className="text-muted-foreground">
        The {CODE_LENGTH}-digit code shown on the host.
      </p>
      <p role="status" className="text-destructive">
        {turnedAway && CODE_SHAPE_NOTICE}
      </p>
    </div>
  )
}

interface OverrunContext {
  flow: PairingFlow
  pairing: boolean
  field: RefObject<HTMLDivElement | null>
}

function refuseOverrun(
  { flow, pairing, field }: OverrunContext,
  event: React.SyntheticEvent<HTMLDivElement>,
  text: string,
) {
  if (pairing) return
  const slots = codeSlotsOf(field.current)
  const at = slots.indexOf(event.target as HTMLInputElement)
  const digits = toAsciiDigits(text)
  if (at + digits.length <= slots.length) return
  event.preventDefault()
  slots[0].focus()
  flow.refuseCode(flow.code.slice(0, at) + digits + flow.code.slice(at + digits.length))
}

function CodeInputs({
  flow,
  pairing,
  fieldRef,
}: {
  flow: PairingFlow
  pairing: boolean
  fieldRef: RefObject<HTMLDivElement | null>
}) {
  const codeHintId = useId()
  const shownCode = flow.code.length > CODE_LENGTH ? '' : flow.code
  const overrun = { flow, pairing, field: fieldRef }

  return (
    <div className="space-y-2 px-6 py-5">
      <Label htmlFor="add-host-code">Pairing code</Label>
      <OtpField
        ref={fieldRef}
        id="add-host-code"
        length={CODE_LENGTH}
        value={shownCode}
        onValueChange={flow.setCode}
        validationType="none"
        inputMode="numeric"
        normalizeValue={toAsciiDigits}
        readOnly={pairing}
        onPasteCapture={(e) => refuseOverrun(overrun, e, e.clipboardData.getData('text/plain'))}
        onChangeCapture={(e) => refuseOverrun(overrun, e, (e.target as HTMLInputElement).value)}
        onInputCapture={holdWhileComposing}
        onKeyDownCapture={holdWhileComposing}
        onCompositionEnd={replayCommittedText}
      >
        <CodeSlots hintId={codeHintId} />
      </OtpField>
      <CodeHint hintId={codeHintId} turnedAway={flow.turnedAway} />
      <StepError error={flow.error} />
    </div>
  )
}

function PairButton({
  ref,
  blocked,
  pairing,
}: {
  ref: RefObject<HTMLButtonElement | null>
  blocked: boolean
  pairing: boolean
}) {
  return (
    <Button
      ref={ref}
      type="submit"
      aria-disabled={blocked || undefined}
      aria-busy={pairing || undefined}
      className="aria-disabled:opacity-64"
    >
      {pairing ? 'Pairing…' : 'Pair'}
    </Button>
  )
}

function CodeStep({ flow, pairing }: { flow: PairingFlow; pairing: boolean }) {
  const fieldRef = useRef<HTMLDivElement>(null)
  const pairRef = useRef<HTMLButtonElement>(null)
  const codeValid = CODE_PATTERN.test(flow.code)
  const focusSlot = (index: number) => codeSlotsOf(fieldRef.current)[index]?.focus()

  function refocusCode() {
    const active = document.activeElement
    if (active === pairRef.current || active === document.body) focusSlot(0)
  }

  async function handleRedeem(e: React.FormEvent) {
    e.preventDefault()
    const outcome = await flow.submitCode()
    const shownLength = flow.code.length > CODE_LENGTH ? 0 : flow.code.length
    if (outcome === 'invalid') focusSlot(Math.min(shownLength, CODE_LENGTH - 1))
    if (outcome === 'failed') refocusCode()
  }

  return (
    <form onSubmit={handleRedeem}>
      <CodeInputs flow={flow} pairing={pairing} fieldRef={fieldRef} />
      <DialogFooter>
        <StepBackButton label="Back" disabled={pairing} onClick={flow.back} />
        <PairButton ref={pairRef} blocked={!codeValid || pairing} pairing={pairing} />
      </DialogFooter>
    </form>
  )
}

function AddHostForm({ pending, onPendingChange, onCancel, onPaired }: AddHostFormProps) {
  const flow = usePairingFlow({ onPaired, pending, onPendingChange })
  if (flow.stage === PAIRING_STAGE.address) {
    return <AddressStep flow={flow} probing={pending === 'probe'} onCancel={onCancel} />
  }
  if (flow.stage === PAIRING_STAGE.fingerprint) return <FingerprintStep flow={flow} />
  return <CodeStep flow={flow} pairing={pending === 'pair'} />
}
