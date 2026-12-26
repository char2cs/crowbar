import type { StepPosition } from '@/features/agent/composer/choice/option/step-position'

const MAX_PEEKS = 2

export interface ChoiceFlow {
  stepping: StepPosition | undefined
  ahead: number
  skip: (() => void) | undefined
  ownsSteps: boolean
}

interface FlowScope {
  position: StepPosition | undefined
  questionCount: number
  step: number
  goToStep: (step: number) => void
}

function ownStepping({ questionCount, step, goToStep }: FlowScope): StepPosition | undefined {
  if (questionCount <= 1) return undefined
  return {
    index: step,
    total: questionCount,
    noun: 'question',
    onPrev: () => goToStep(step - 1),
    onNext: () => goToStep(step + 1),
  }
}

function skipAction(own: StepPosition | undefined, scope: FlowScope): (() => void) | undefined {
  if (own) return scope.step < scope.questionCount - 1 ? own.onNext : undefined
  const { position } = scope
  return position && position.index < position.total - 1 ? position.onNext : undefined
}

export function choiceFlow(scope: FlowScope): ChoiceFlow {
  const own = scope.position ? undefined : ownStepping(scope)
  const stepping = scope.position ?? own
  const ahead = stepping ? Math.min(MAX_PEEKS, stepping.total - 1 - stepping.index) : 0
  return { stepping, ahead, skip: skipAction(own, scope), ownsSteps: own !== undefined }
}
