import { Skeleton } from '@/components/ui/decoration/skeleton'

const SKELETON_COUNT = [1, 2]

function SummaryRow() {
  return (
    <div className="flex h-9 items-center gap-2 mx-1.5 px-2">
      <Skeleton className="h-5 w-5 rounded-md flex-shrink-0" />
      <Skeleton className="h-3 flex-1 rounded" />
      <Skeleton className="h-3 w-8 rounded" />
    </div>
  )
}

function ChildRow() {
  return (
    <div className="flex h-9 items-center gap-2 mx-1.5 px-2 pl-6">
      <Skeleton className="h-3 flex-1 rounded" />
      <Skeleton className="h-3 w-12 rounded" />
    </div>
  )
}

function GroupRows() {
  return (
    <div className="space-y-0.5">
      <div className="flex h-9 items-center gap-2 mx-1.5 px-2">
        <Skeleton className="h-5 w-5 rounded-md flex-shrink-0" />
        <Skeleton className="h-3 w-24 rounded" />
      </div>
      {SKELETON_COUNT.map((j) => (
        <ChildRow key={j} />
      ))}
    </div>
  )
}

export function SidebarSkeleton() {
  return (
    <div className="py-1 px-2 space-y-0.5">
      {SKELETON_COUNT.map((i) => (
        <SummaryRow key={i} />
      ))}
      <div className="my-1 mx-3 h-px bg-border" />
      {SKELETON_COUNT.map((i) => (
        <GroupRows key={i} />
      ))}
    </div>
  )
}
