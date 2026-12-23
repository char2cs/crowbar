import { createFileRoute, redirect } from '@tanstack/react-router'
import { landingFor, ShellLanding } from '@/components/layout/shell-landing'
import { useProjectStore } from '@/core/entities/selection/active-project'
import { readSelect } from '@/core/entities/selection/select'

export const Route = createFileRoute('/_shell/')({
  beforeLoad: () => {
    const landing = landingFor(
      readSelect((state) => state),
      useProjectStore.getState().activeProjectId,
    )
    if (landing) throw redirect(landing)
  },
  component: ShellLanding,
})
