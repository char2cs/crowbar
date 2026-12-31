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
  private var table: Table?
  private var waiting: [Data] = []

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
    guard let table else { return waiting.append(request) }
    do {
      try table.draw(request)()
    } catch {
      Logger().error("Rust asked for something that this app can't do: \(error)")
    }
  }

  @objc private func shown(_ note: Notification) {
    guard table == nil,
      let window = note.object as? UIWindow,
      let host = window.rootViewController
    else { return }
    let interface = Interface(
      in: window,
      host: host,
      camera: PhoneCamera().source,
      wire: Wire(
        ask: { [weak self] in self?.ask($0) ?? Data() },
        say: { [weak self] in self?.tell($0) }
      )
    )
    table = Table(interface)
    let asked = waiting
    waiting = []
    for request in asked { follow(request) }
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
    guard let text = written(message) else { return nil }
    return text.withUnsafeBytes { raw in
      let bytes = raw.bindMemory(to: UInt8.self)
      return rust(bytes.baseAddress, bytes.count)
    }
  }

  private func written(_ message: Message) -> Data? {
    do {
      return try message.json()
    } catch {
      Logger().error("A message could not be written for Rust: \(error)")
      return nil
    }
  }
}
