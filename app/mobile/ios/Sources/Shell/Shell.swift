import OSLog
import UIKit

@main
@MainActor
final class Shell: NSObject {
  typealias Main = (
    UnsafeMutableRawPointer?,
    @convention(c) (UnsafeMutableRawPointer?, UnsafePointer<UInt8>?, Int) -> Void,
    UnsafeMutablePointer<CrowbarDone>
  ) -> Void

  private let done = UnsafeMutablePointer<CrowbarDone>.allocate(capacity: 1)
  private var fingers: Fingers?
  private var keyboard: Keyboard?

  static func main() {
    Shell().start(crowbar_main)
  }

  func start(_ main: Main) {
    NotificationCenter.default.addObserver(
      self,
      selector: #selector(shown),
      name: UIWindow.didBecomeKeyNotification,
      object: nil
    )
    main(
      Unmanaged.passRetained(self).toOpaque(),
      { swift, bytes, length in
        guard let swift, let bytes else { return }
        let shell = Unmanaged<Shell>.fromOpaque(swift).takeUnretainedValue()
        let message = Data(bytes: bytes, count: length)
        MainActor.assumeIsolated { shell.follow(message) }
      },
      done
    )
  }

  private func follow(_ request: Data) {
    let text = String(bytes: request, encoding: .utf8) ?? ""
    Logger().error("Rust asked for something that this app can't do: \(text)")
  }

  @objc private func shown(_ note: Notification) {
    guard fingers == nil,
      let host = (note.object as? UIWindow)?.rootViewController?.view
    else { return }
    let tell = { [weak self] (message: Message) in self?.tell(message) ?? Data() }
    fingers = Fingers(on: host, tell: tell)
    keyboard = Keyboard(under: host, tell: tell)
  }

  private func tell(_ message: Message) -> Data {
    guard let text = try? JSONEncoder().encode(message) else { return Data() }
    let done = done.pointee
    return text.withUnsafeBytes { raw in
      let bytes = raw.bindMemory(to: UInt8.self)
      let answer = done.call(done.object, bytes.baseAddress, bytes.count)
      return Data(UnsafeBufferPointer(start: answer.bytes, count: answer.length))
    }
  }
}
