import { createFileRoute, redirect } from '@tanstack/react-router'
import { landingFor, ShellLanding } from '@/components/layout/shell/shell-landing'
import { useProjectStore } from '@/core/entities/selection/active-project'
import { readSelect, selectSpaces } from '@/core/entities/selection/select'

export const Route = createFileRoute('/_shell/')({
  beforeLoad: () => {
    const landing = landingFor(readSelect(selectSpaces), useProjectStore.getState().activeProjectId)
    if (landing) throw redirect(landing)
  },
  component: ShellLanding,
})
