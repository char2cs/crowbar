import { modal } from '@crowbar/pane-sdk'
import { CANCEL_LABEL } from '@/discard/discard-copy'
import { useDialogPage } from '@/discard/use-dialog-page'
import { MoveForm } from './move-form'
import type { MoveOptions } from './move-options'
import { MOVE_LEAD, NO_REPOSITORY, OPTIONS_FAILED } from './move-to-branch-copy'
import { useMoveOptions } from './use-move-options'
import '@/discard/confirm.css'

const WORKING = 'true'

export function MoveToBranchModal() {
  const fitted = useDialogPage()
  const load = useMoveOptions()
  const options = load.status === 'ready' ? load.options : undefined
  const movable = options !== undefined && hasPlace(options)

  return (
    <section ref={fitted} className="dc-root">
      {load.status === 'failed' && <p role="alert">{OPTIONS_FAILED}</p>}
      {options && <p>{movable ? MOVE_LEAD : NO_REPOSITORY}</p>}
      {movable && <MoveForm options={options} working={modal.params().working === WORKING} />}
      {!movable && (
        <footer>
          <button type="button" onClick={() => modal.close()}>
            {CANCEL_LABEL}
          </button>
        </footer>
      )}
    </section>
  )
}

function hasPlace({ inRepository, repositories }: MoveOptions): boolean {
  return inRepository || repositories.length > 0
}
