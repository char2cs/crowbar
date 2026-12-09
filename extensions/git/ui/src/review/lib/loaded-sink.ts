import type { ReadSink } from '../types/read-sink'

function handOver<T>(setValue: (value: T) => void, onLoaded: () => void, value: T): void {
  setValue(value)
  onLoaded()
}

function keepFound<T>(setFound: (found: T) => void, found: T | null): void {
  if (found) setFound(found)
}

export function loadedSink<T>(
  setValue: (value: T) => void,
  onLoaded: () => void,
  onFailed: () => void,
): ReadSink<T> {
  return { arrived: (value) => handOver(setValue, onLoaded, value), failed: onFailed }
}

export function foundSink<T>(
  setFound: (found: T) => void,
  onFailed: () => void,
): ReadSink<T | null> {
  return { arrived: (found) => keepFound(setFound, found), failed: onFailed }
}
