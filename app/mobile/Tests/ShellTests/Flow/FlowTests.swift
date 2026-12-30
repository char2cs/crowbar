import Foundation
import XCTest

final class FlowTests: XCTestCase {
  @MainActor
  private final class Lines {
    var coming: [String]
    var sent: [String] = []

    init(_ coming: [String]) { self.coming = coming }

    func next() -> Data? { coming.isEmpty ? nil : Data(coming.removeFirst().utf8) }

    func send(_ line: Data) { sent.append(String(bytes: line, encoding: .utf8) ?? "") }
  }

  @MainActor
  private struct Counting: Hand {
    func follow(_ order: Order) -> Answer {
      Answer(id: order.id, timesAtRest: order.id + 1)
    }
  }

  @MainActor
  func testEveryLineGetsOneAnswerUntilTheRunnerGoes() throws {
    let order = #"{"id":4,"settles":"still","patience":1,"command":{"look":{"_0":{"list":{}}}}}"#
    let cases: [(lines: [String], want: [String])] = [
      ([], []),
      ([order], [#""id":4"#]),
      (["{}", order], ["can't read this order", #""timesAtRest":5"#]),
    ]
    for (lines, want) in cases {
      let runner = Lines(lines)
      try Flow(next: runner.next, send: runner.send, hand: Counting()).run()
      XCTAssertEqual(runner.sent.count, want.count)
      for (sent, part) in zip(runner.sent, want) { XCTAssertTrue(sent.contains(part), sent) }
    }
  }
}
