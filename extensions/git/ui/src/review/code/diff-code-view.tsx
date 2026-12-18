import { CodeView } from '@pierre/diffs/react'
import type { CodeViewHandle, CodeViewProps } from '@pierre/diffs/react'
import { useMemo } from 'react'
import type { Ref } from 'react'
import { useThemeType } from '@/review/theme/use-theme-type'

type DiffCodeViewProps<Annotation> = CodeViewProps<Annotation, undefined> & {
  viewKey?: string
  ref?: Ref<CodeViewHandle<Annotation, undefined>>
}

export function DiffCodeView<Annotation = undefined>({
  viewKey,
  ref,
  options,
  ...props
}: DiffCodeViewProps<Annotation>) {
  const themeType = useThemeType()
  const themed = useMemo(() => ({ ...options, themeType }), [options, themeType])
  return (
    <div className="rv-contents">
      <CodeView<Annotation> key={viewKey} ref={ref} options={themed} {...props} />
    </div>
  )
}
