@preconcurrency import AVFoundation
import OSLog

@MainActor
final class PhoneCamera: NSObject {
  private let session = AVCaptureSession()
  private let queue = DispatchQueue(label: "camera")
  private var read: CameraSource.Read?
  private var wake: CameraWake?

  var source: CameraSource {
    CameraSource(
      access: { AVCaptureDevice.authorizationStatus(for: .video) },
      ask: { await AVCaptureDevice.requestAccess(for: .video) },
      start: start,
      stop: stop
    )
  }

  private func start(
    in preview: CameraPreview,
    read: @escaping CameraSource.Read
  ) async -> Bool {
    guard let device = AVCaptureDevice.default(for: .video), connect(device) else { return false }
    self.read = read
    wake = wake ?? CameraWake(of: session) { [weak self] in self?.runAgain() }
    preview.show(session, of: device)
    await withCheckedContinuation { run($0) }
    return true
  }

  private func run(_ done: CheckedContinuation<Void, Never>) {
    queue.async { [session] in
      session.startRunning()
      done.resume()
    }
  }

  private func runAgain() {
    guard read != nil else { return }
    queue.async { [session] in session.startRunning() }
  }

  private func stop() {
    read = nil
    queue.async { [session] in session.stopRunning() }
  }

  private func connect(_ device: AVCaptureDevice) -> Bool {
    guard session.inputs.isEmpty else { return true }
    do {
      return add(try AVCaptureDeviceInput(device: device))
    } catch {
      Logger().error("The camera could not be opened: \(error)")
      return false
    }
  }

  private func add(_ input: AVCaptureDeviceInput) -> Bool {
    let codes = AVCaptureMetadataOutput()
    guard session.canAddInput(input), session.canAddOutput(codes) else { return false }
    session.beginConfiguration()
    session.addInput(input)
    session.addOutput(codes)
    session.isMultitaskingCameraAccessEnabled = session.isMultitaskingCameraAccessSupported
    codes.setMetadataObjectsDelegate(self, queue: .main)
    codes.metadataObjectTypes = codes.availableMetadataObjectTypes.filter { $0 == .qr }
    session.commitConfiguration()
    return true
  }
}

extension PhoneCamera: AVCaptureMetadataOutputObjectsDelegate {
  nonisolated func metadataOutput(
    _ output: AVCaptureMetadataOutput,
    didOutput objects: [AVMetadataObject],
    from connection: AVCaptureConnection
  ) {
    let codes = objects.compactMap { $0 as? AVMetadataMachineReadableCodeObject }
    let texts = Set(codes.compactMap(\.stringValue))
    MainActor.assumeIsolated { read?(texts) }
  }
}
