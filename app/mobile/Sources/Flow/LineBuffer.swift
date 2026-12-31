import Foundation

struct LineBuffer {
  private static let end = UInt8(ascii: "\n")

  private var waiting = Data()

  mutating func add(_ bytes: Data) {
    waiting.append(bytes)
  }

  mutating func next() -> Data? {
    guard let end = waiting.firstIndex(of: Self.end) else { return nil }
    let line = Data(waiting[..<end])
    waiting = Data(waiting[waiting.index(after: end)...])
    return line
  }
}
