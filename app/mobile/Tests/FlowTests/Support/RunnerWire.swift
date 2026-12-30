import Foundation

@MainActor
final class RunnerWire {
  private static let host = "127.0.0.1"
  private static let chunk = 65_536
  private static let end = Data("\n".utf8)

  private let input: InputStream
  private let output: OutputStream
  private var buffer = LineBuffer()

  init(port: Int) throws {
    var (input, output): (InputStream?, OutputStream?)
    Stream.getStreamsToHost(
      withName: Self.host,
      port: port,
      inputStream: &input,
      outputStream: &output
    )
    guard let input, let output else {
      throw Problem(what: "There is no runner at port \(port)")
    }
    self.input = input
    self.output = output
    input.open()
    output.open()
  }

  func next() throws -> Data? {
    while true {
      if let line = buffer.next() { return line }
      guard let bytes = try read() else { return nil }
      buffer.add(bytes)
    }
  }

  func send(_ line: Data) throws {
    var waiting = (line + Self.end)[...]
    while !waiting.isEmpty {
      let sent = waiting.withUnsafeBytes(write)
      guard sent > 0 else { throw lost(output) }
      waiting = waiting.dropFirst(sent)
    }
  }

  private func write(_ raw: UnsafeRawBufferPointer) -> Int {
    guard let bytes = raw.bindMemory(to: UInt8.self).baseAddress else { return 0 }
    return output.write(bytes, maxLength: raw.count)
  }

  private func read() throws -> Data? {
    var bytes = [UInt8](repeating: 0, count: Self.chunk)
    let count = input.read(&bytes, maxLength: bytes.count)
    guard count >= 0 else { throw lost(input) }
    return count == 0 ? nil : Data(bytes.prefix(count))
  }

  private func lost(_ stream: Stream) -> any Error {
    stream.streamError ?? Problem(what: "The runner is gone")
  }
}
