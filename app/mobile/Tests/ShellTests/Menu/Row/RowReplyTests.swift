import UIKit
import XCTest

@testable import Crowbar

final class RowReplyTests: XCTestCase {
  @MainActor
  func testRustSaysWhatIsUnderTheFinger() throws {
    let cases: [(Data, String?)] = [
      (try Contract.example("requests", "row"), "thread-1"),
      (Data(#"{"kind":"row","row":null}"#.utf8), nil),
      (Data(), nil),
    ]
    for (answer, row) in cases {
      let rust = Rust(answering: answer)
      let point = CGPoint(x: 200, y: 260)
      XCTAssertEqual(RowReply.row(at: point, from: Answers(ask: rust.ask))?.id, row)
      XCTAssertEqual(rust.told, [.findRow(place: Spot(point))])
    }
  }
}
