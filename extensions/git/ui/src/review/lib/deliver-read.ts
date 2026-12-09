import type { ReadSink } from '../types/read-sink'
import type { ReadWatch } from '../types/read-watch'

export async function deliverRead<T>(
  pending: Promise<T>,
  sink: ReadSink<T>,
  watch: ReadWatch,
): Promise<void> {
  try {
    const value = await pending
    if (!watch.cancelled) sink.arrived(value)
  } catch (error) {
    if (!watch.cancelled) sink.failed(error)
  }
}
