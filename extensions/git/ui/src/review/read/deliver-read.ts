import type { ReadSink } from './read-sink'
import type { ReadWatch } from './read-watch'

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
