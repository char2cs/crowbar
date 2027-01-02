import { modal } from '@crowbar/pane-sdk'
import { useId, type KeyboardEvent } from 'react'
import { CANCEL_LABEL } from '@/discard/discard-copy'
import type { MoveOptions } from './move-options'
import {
  MOVE_LABEL,
  NAME_HINT,
  NAME_LABEL,
  REPOSITORY_HINT,
  REPOSITORY_LABEL,
  WAITS_FOR_TURN,
  changedFilesLine,
} from './move-to-branch-copy'
import type { RepositoryChoice } from './repository-choice'
import { useMoveForm } from './use-move-form'

interface MoveFormProps {
  options: MoveOptions
  working: boolean
}

export function MoveForm({ options, working }: MoveFormProps) {
  const form = useMoveForm(options)
  const { inRepository, repositories, changedFiles } = options

  return (
    <>
      <NameField
        name={form.name}
        problem={form.problem}
        onName={form.setName}
        onEnter={() => void form.confirm()}
      />
      {!inRepository && (
        <RepositoryField
          repositories={repositories}
          chosen={form.repository}
          onChoose={form.setRepository}
        />
      )}
      {changedFiles > 0 && <p>{changedFilesLine(changedFiles)}</p>}
      {working && <p>{WAITS_FOR_TURN}</p>}
      <footer>
        <button type="button" onClick={() => modal.close()}>
          {CANCEL_LABEL}
        </button>
        <button
          type="button"
          data-primary
          disabled={!form.ready}
          onClick={() => void form.confirm()}
        >
          {MOVE_LABEL}
        </button>
      </footer>
    </>
  )
}

interface NameFieldProps {
  name: string
  problem: string
  onName: (name: string) => void
  onEnter: () => void
}

function NameField({ name, problem, onName, onEnter }: NameFieldProps) {
  const problemId = useId()
  const failed = problem !== ''

  function confirmOnEnter(event: KeyboardEvent) {
    const composing = event.nativeEvent.isComposing
    if (event.key === 'Enter' && !composing) onEnter()
  }

  return (
    <div data-field>
      <label>
        {NAME_LABEL}
        <input
          type="text"
          autoFocus
          autoCapitalize="off"
          autoComplete="off"
          spellCheck={false}
          placeholder={NAME_HINT}
          value={name}
          aria-invalid={failed}
          aria-describedby={failed ? problemId : undefined}
          onChange={(event) => onName(event.target.value)}
          onKeyDown={confirmOnEnter}
        />
      </label>
      {failed && (
        <span id={problemId} role="alert">
          {problem}
        </span>
      )}
    </div>
  )
}

interface RepositoryFieldProps {
  repositories: RepositoryChoice[]
  chosen: string
  onChoose: (repository: string) => void
}

function RepositoryField({ repositories, chosen, onChoose }: RepositoryFieldProps) {
  return (
    <div data-field>
      <label>
        {REPOSITORY_LABEL}
        <select value={chosen} onChange={(event) => onChoose(event.target.value)}>
          <option value="" disabled hidden>
            {REPOSITORY_HINT}
          </option>
          {repositories.map(({ key, label }) => (
            <option key={key} value={key}>
              {label}
            </option>
          ))}
        </select>
      </label>
    </div>
  )
}
