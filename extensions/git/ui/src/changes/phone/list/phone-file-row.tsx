import { CheckBox } from '@/review/control/check-box'
import type { ListedFile } from '@/listing/listed-file'
import { statusLetter, statusTone } from '@/listing/status/status-appearance'
import { placeOf, sentenceOf } from './file-words'

interface PhoneFileRowProps {
  file: ListedFile
  threads: number
  viewed: boolean
  tick: 'none' | 'space' | 'on' | 'off'
  onOpen(path: string): void
  onTick(path: string): void
}

function Tick({ file, tick, onTick }: Pick<PhoneFileRowProps, 'file' | 'tick' | 'onTick'>) {
  if (tick === 'space') return <span className="ph-tick" />
  return (
    <label className="ph-tick">
      <CheckBox
        aria-label={`Commit ${file.path}`}
        checked={tick === 'on'}
        onChange={() => onTick(file.path)}
      />
    </label>
  )
}

function Numbers({ file, threads }: Pick<PhoneFileRowProps, 'file' | 'threads'>) {
  const { status, additions, deletions } = file
  return (
    <span className="ph-numbers">
      {status !== 'modified' && <span data-tone={statusTone(status)}>{statusLetter(status)}</span>}
      {additions > 0 && <span data-tone="positive">+{additions}</span>}
      {deletions > 0 && <span data-tone="negative">−{deletions}</span>}
      {threads > 0 && <span className="ch-threads">{threads}</span>}
    </span>
  )
}

export function PhoneFileRow(props: PhoneFileRowProps) {
  const { file, threads, viewed, tick, onOpen } = props
  const { name, folder } = placeOf(file.path)
  return (
    <div className="ph-row" data-viewed={viewed}>
      {tick !== 'none' && <Tick {...props} />}
      <button
        type="button"
        className="ph-file"
        aria-label={sentenceOf(file, { threads, viewed })}
        onClick={() => onOpen(file.path)}
      >
        <span className="ph-words">
          <span className="ph-name">{name}</span>
          <span className="ph-folder">
            <bdi>{folder}</bdi>
          </span>
        </span>
        <Numbers file={file} threads={threads} />
      </button>
    </div>
  )
}
