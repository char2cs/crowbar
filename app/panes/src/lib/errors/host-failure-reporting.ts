export interface HostFailureReporting {
  words(error: unknown): string | null
  note(error: unknown): void
}

class HostFailureReportingSlot {
  private reporting: HostFailureReporting = { words: () => null, note: () => undefined }

  register(reporting: HostFailureReporting): void {
    this.reporting = reporting
  }

  current(): HostFailureReporting {
    return this.reporting
  }
}

const slot = new HostFailureReportingSlot()

export const registerHostFailureReporting = (reporting: HostFailureReporting): void =>
  slot.register(reporting)

export const hostFailureReporting = (): HostFailureReporting => slot.current()
