import Foundation
import XCTest

final class LineBufferTests: XCTestCase {
  private func read(
    _ chunk: String,
    from buffer: inout LineBuffer
  ) -> [String] {
    buffer.add(Data(chunk.utf8))
    var lines: [String] = []
    while let line = buffer.next() { lines.append(String(bytes: line, encoding: .utf8) ?? "") }
    return lines
  }

  func testLinesComeOutWholeHoweverTheyArrive() {
    let cases: [(chunks: [String], want: [String])] = [
      (["one\n"], ["one"]),
      (["o", "ne\ntw", "o\n"], ["one", "two"]),
      (["one\ntwo\nthr"], ["one", "two"]),
      (["one"], []),
    ]
    for (chunks, want) in cases {
      var buffer = LineBuffer()
      var lines: [String] = []
      for chunk in chunks { lines += read(chunk, from: &buffer) }
      XCTAssertEqual(lines, want)
    }
  }
}
