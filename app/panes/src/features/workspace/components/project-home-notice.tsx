import { useParams } from '@tanstack/react-router'
import { selectSpaces, useSelect } from '@/core/entities/selection/select'
import { useHostUnavailable } from '@/lib/host/availability/host-unavailability'

export function ProjectHomeNotice() {
  const { projectId } = useParams({ from: '/_shell/ide/$projectId/home' })
  const listed = useSelect((s) => selectSpaces(s).some((space) => space.id === projectId))
  const unavailable = useHostUnavailable({ projectId })

  if (!listed && unavailable) {
    return (
      <div className="flex flex-1 flex-col items-center justify-center gap-1 text-sm text-muted-foreground">
        <span>Project Home unavailable</span>
        <span className="text-xs">Connect to this project's host to load it.</span>
      </div>
    )
  }
  return null
}
