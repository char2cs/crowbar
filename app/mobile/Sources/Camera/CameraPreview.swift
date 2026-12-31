@preconcurrency import AVFoundation
import UIKit

@MainActor
final class CameraPreview {
  let picture = AVCaptureVideoPreviewLayer()
  private var turning: NSKeyValueObservation?
  private var level: AVCaptureDevice.RotationCoordinator?

  init(in host: CALayer) {
    picture.videoGravity = .resizeAspectFill
    host.addSublayer(picture)
  }

  func show(
    _ session: AVCaptureSession,
    of device: AVCaptureDevice
  ) {
    guard picture.session !== session else { return }
    picture.session = session
    let level = AVCaptureDevice.RotationCoordinator(device: device, previewLayer: picture)
    self.level = level
    turning = level.observe(
      \.videoRotationAngleForHorizonLevelPreview,
      options: [.initial, .new]
    ) { [weak self] _, change in
      guard let angle = change.newValue else { return }
      MainActor.assumeIsolated { self?.turn(to: angle) }
    }
  }

  private func turn(to angle: CGFloat) {
    guard let connection = picture.connection,
      connection.isVideoRotationAngleSupported(angle)
    else { return }
    connection.videoRotationAngle = angle
  }
}
