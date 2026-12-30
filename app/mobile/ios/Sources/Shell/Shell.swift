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
    let tell: (Message) -> Void = { [weak self] in self?.tell($0) }
    fingers = Fingers(on: host, ask: { [weak self] in self?.ask($0) ?? Data() }, tell: tell)
    keyboard = Keyboard(under: host, tell: tell)
  }

  private func ask(_ question: Message) -> Data {
    let done = done.pointee
    return handOver(question) { bytes, count in
      let answer = done.ask(done.object, bytes, count)
      return Data(UnsafeBufferPointer(start: answer.bytes, count: answer.length))
    } ?? Data()
  }

  private func tell(_ message: Message) {
    let done = done.pointee
    _ = handOver(message) { done.tell(done.object, $0, $1) }
  }

  private func handOver<Answer>(
    _ message: Message,
    to rust: (UnsafePointer<UInt8>?, Int) -> Answer
  ) -> Answer? {
    guard let text = try? JSONEncoder().encode(message) else { return nil }
    return text.withUnsafeBytes { raw in
      let bytes = raw.bindMemory(to: UInt8.self)
      return rust(bytes.baseAddress, bytes.count)
    }
  }
}
