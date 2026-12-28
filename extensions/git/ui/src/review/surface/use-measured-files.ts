import { useCallback, useEffect, useRef, useState } from 'react'
import type { DiffScope } from '@/listing/diff-scope'
import type { ListedFile } from '@/listing/listed-file'
import { getListedFile } from '@/listing/listing-api'
import { deliverRead } from '@/review/read/deliver-read'

interface Measurement {
  listed: ListedFile | undefined
  file: ListedFile
}

type Measurements = ReadonlyMap<string, Measurement>

function listedAt(files: readonly ListedFile[], path: string): ListedFile | undefined {
  return files.find((file) => file.path === path)
}

function outdatedIn(measurements: Measurements, files: readonly ListedFile[]): string | undefined {
  const isOutdated = ([path, { listed }]: [string, Measurement]) => listedAt(files, path) !== listed
  return [...measurements].find(isOutdated)?.[0]
}

function withMeasured(
  current: Measurements,
  path: string,
  { listed, file }: { listed?: ListedFile; file?: ListedFile },
): Measurements {
  const others = [...current].filter(([known]) => known !== path)
  if (!listed || !file?.parts) return new Map(others)
  return new Map([...others, [path, { listed, file }]])
}

function readMeasure(
  scope: DiffScope,
  path: string,
  settle: (file?: ListedFile) => void,
): () => void {
  const watch = { cancelled: false }
  const sink = { arrived: settle, failed: () => settle() }
  void deliverRead(getListedFile(scope, path), sink, watch)
  return () => {
    watch.cancelled = true
  }
}

export function useMeasuredFiles({ wsId, commit }: DiffScope, files: readonly ListedFile[]) {
  const [measurements, setMeasurements] = useState<Measurements>(new Map())
  const listed = useRef(files)
  const outdated = outdatedIn(measurements, files)

  const keep = useCallback((path: string, file?: ListedFile) => {
    const measurement = { listed: listedAt(listed.current, path), file }
    setMeasurements((current) => withMeasured(current, path, measurement))
  }, [])

  useEffect(() => {
    listed.current = files
  }, [files])

  useEffect(() => {
    if (outdated === undefined) return
    return readMeasure({ wsId, commit }, outdated, (file) => keep(outdated, file))
  }, [wsId, commit, files, outdated, keep])

  const measure = useCallback((file: ListedFile) => keep(file.path, file), [keep])

  const measuredFile = useCallback(
    (file: ListedFile) => (file.parts ? file : (measurements.get(file.path)?.file ?? file)),
    [measurements],
  )

  return { measure, measuredFile }
}
