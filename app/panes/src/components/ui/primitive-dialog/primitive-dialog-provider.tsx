import {
  lazy,
  Suspense,
  useCallback,
  useEffect,
  useRef,
  useState,
  type ComponentType,
  type ReactNode,
} from 'react'
import type { DialogHostProps } from '@/components/ui/dialog-host/dialog-host-props'
import { dialogQueue } from '@/components/ui/dialog-host/dialog-queue'
import type { DialogRequest } from '@/components/ui/dialog-host/dialog-request'

function DismissOnMount({ request, onSettled }: DialogHostProps) {
  const settled = useRef(false)

  useEffect(() => {
    if (settled.current) return
    settled.current = true
    request.onDismiss()
    onSettled()
  }, [request, onSettled])

  return null
}

const DialogHost = lazy<ComponentType<DialogHostProps>>(() =>
  import('../dialog-host/dialog-host').then(
    (module) => ({ default: module.DialogHost }),
    () => ({ default: DismissOnMount }),
  ),
)

function useDialogQueue() {
  const [queue, setQueue] = useState<DialogRequest[]>([])

  useEffect(() => {
    const detach = dialogQueue.attach((request) => setQueue((current) => [...current, request]))
    const pending = dialogQueue.drain()

    if (pending.length > 0) setQueue((current) => [...current, ...pending])

    return detach
  }, [])

  const dequeue = useCallback(() => setQueue((current) => current.slice(1)), [])

  return { active: queue[0], dequeue }
}

export function PrimitiveDialogProvider({ children }: { children: ReactNode }) {
  const { active, dequeue } = useDialogQueue()

  return (
    <>
      {children}
      {active ? (
        <Suspense fallback={null}>
          <DialogHost key={active.id} request={active} onSettled={dequeue} />
        </Suspense>
      ) : null}
    </>
  )
}
