import { useEffect, useState } from 'react'
import { FolderSimpleIcon } from '@phosphor-icons/react'
import { ChatThreadHeaderView } from '@/features/tabs/components/header/chat-thread-header-view'
import type { NativeFiles } from '@/features/window/native-chrome/screen/native-files'
import { receiveShellSnapshots } from '@/lib/shell/shell-page-bridge'
import { useSurfaceThemeColor } from '@/features/window/hooks/use-surface-theme-color'
import { MobileFilesList } from './mobile-files-list'
import { MobileFilesSearch } from './mobile-files-search'

const EMPTY_ICON_SIZE = 32

function NoWorkspace() {
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-2 px-8 pb-24 text-center">
      <FolderSimpleIcon
        aria-hidden="true"
        size={EMPTY_ICON_SIZE}
        className="text-muted-foreground"
      />
      <p className="font-heading text-[length:calc(19px*var(--app-ui-scale))] leading-[calc(24px*var(--app-ui-scale))] tracking-tight">
        No workspace selected
      </p>
      <p className="text-[length:calc(15px*var(--app-ui-scale))] text-muted-foreground">
        Open a chat to browse its files.
      </p>
    </div>
  )
}

export function MobileFilesPage() {
  useSurfaceThemeColor()
  const [snapshot, setSnapshot] = useState<NativeFiles | null>(null)
  useEffect(() => receiveShellSnapshots<NativeFiles>('files', setSnapshot), [])
  const [query, setQuery] = useState('')

  return (
    <div className="flex h-dvh flex-col overflow-hidden bg-chrome-bg pt-[env(safe-area-inset-top)] text-foreground">
      {snapshot?.header ? (
        <>
          <header className="flex shrink-0 flex-col gap-2 px-4 pt-1 pb-2">
            <ChatThreadHeaderView model={snapshot.header} />
            <MobileFilesSearch query={query} onQueryChange={setQuery} />
          </header>
          <MobileFilesList snapshot={snapshot} query={query} />
        </>
      ) : null}
      {snapshot && !snapshot.header ? <NoWorkspace /> : null}
    </div>
  )
}
