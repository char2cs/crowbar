import { Button } from '@/components/ui/button/button'
import { Dialog } from '@/components/ui/dialog/dialog'
import { DialogFooter } from '@/components/ui/dialog/dialog-footer'
import { DialogHeader } from '@/components/ui/dialog/dialog-header'
import { DialogContent } from '@/components/ui/dialog/dialog-content'
import { DialogTitle } from '@/components/ui/dialog/dialog-title'
import { Label } from '@/components/ui/input/label'
import type { Minted } from '@/features/hosts/types/device/minted'
import type { PairingOffer } from '@/features/hosts/types/device/pairing-offer'

interface AddDeviceDialogProps {
  minted: Minted | null
  onNewCode: () => void
  onClose: () => void
}

const CODE_GROUP_LENGTH = 3

const groupCode = (code: string) =>
  `${code.slice(0, CODE_GROUP_LENGTH)} ${code.slice(CODE_GROUP_LENGTH)}`

const until = (iso: string) =>
  new Date(iso).toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="space-y-2">
      <Label>{label}</Label>
      {children}
    </div>
  )
}

const VALUE_BOX =
  'break-all rounded-lg border bg-muted/50 px-3 py-2 font-mono text-[length:calc(12px*var(--app-ui-scale))]'

function OfferBody({ offer }: { offer: PairingOffer }) {
  return (
    <div className="space-y-5 px-6 py-5">
      <p className="text-sm text-muted-foreground">
        In Crowbar on the device, add a host with the address, check the fingerprint matches, then
        enter the code.
      </p>
      <Field label="Pairing code">
        <div
          aria-label={`Pairing code ${offer.code}`}
          data-selectable
          className={`${VALUE_BOX} text-center text-2xl tracking-widest`}
        >
          {groupCode(offer.code)}
        </div>
        <p className="text-[length:calc(12px*var(--app-ui-scale))] text-muted-foreground">
          Works once, until {until(offer.expiresAt)}.
        </p>
      </Field>
      <Field label={offer.addresses.length > 1 ? 'Addresses' : 'Address'}>
        {offer.addresses.length === 0 ? (
          <p className="text-[length:calc(12px*var(--app-ui-scale))] text-muted-foreground">
            This computer’s own address and the listening port.
          </p>
        ) : (
          offer.addresses.map((address) => (
            <div key={address} className={VALUE_BOX} data-selectable>
              {address}
            </div>
          ))
        )}
      </Field>
      <Field label="Fingerprint">
        <div className={VALUE_BOX} data-selectable>
          {offer.serverFingerprint}
        </div>
      </Field>
    </div>
  )
}

export function AddDeviceDialog({ minted, onNewCode, onClose }: AddDeviceDialogProps) {
  return (
    <Dialog open={minted !== null} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-w-md">
        <DialogHeader>
          <DialogTitle>Add a device</DialogTitle>
        </DialogHeader>
        {minted?.state === 'ready' && <OfferBody offer={minted.offer} />}
        {minted?.state === 'minting' && (
          <p role="status" className="px-6 py-5 text-sm text-muted-foreground">
            Making a code…
          </p>
        )}
        {minted?.state === 'failed' && (
          <p role="alert" className="px-6 py-5 text-sm text-destructive">
            Couldn’t make a code. Check that device connections are on, then try again.
          </p>
        )}
        <DialogFooter>
          <Button
            variant="ghost"
            type="button"
            disabled={minted?.state === 'minting'}
            onClick={onNewCode}
          >
            New code
          </Button>
          <Button type="button" onClick={onClose}>
            Done
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
