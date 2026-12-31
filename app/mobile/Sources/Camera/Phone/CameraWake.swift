import AVFoundation
import Foundation

@MainActor
final class CameraWake {
  private static let ends: [Notification.Name] = [
    AVCaptureSession.interruptionEndedNotification, AVCaptureSession.runtimeErrorNotification,
  ]

  private let watchers: [any NSObjectProtocol]

  init(
    of session: AnyObject,
    from center: NotificationCenter = .default,
    wake: @escaping @MainActor () -> Void
  ) {
    let hear = Self.hear(wake)
    watchers = Self.ends.map {
      center.addObserver(forName: $0, object: session, queue: .main, using: hear)
    }
  }

  private static func hear(
    _ wake: @escaping @MainActor () -> Void
  ) -> @Sendable (Notification) -> Void {
    { note in
      guard canRun(after: note) else { return }
      MainActor.assumeIsolated { wake() }
    }
  }

  private nonisolated static func canRun(after note: Notification) -> Bool {
    let error = note.userInfo?[AVCaptureSessionErrorKey] as? AVError
    return error.map { $0.code == .mediaServicesWereReset } ?? true
  }
}
