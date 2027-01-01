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
      let found = RowReply.row(at: point, in: Stage.lit().view, from: Answers(ask: rust.ask))
      XCTAssertEqual(found?.id, row)
      XCTAssertEqual(rust.told, [.findRow(place: Spot(point))])
    }
  }

  @MainActor
  func testNoRowIsUnderAFingerThatTouchesGlass() throws {
    let host = Stage.lit().view
    let glass = UIView(frame: CGRect(x: 12, y: 600, width: 376, height: 44))
    GlassLayer(over: host).addSubview(glass)
    let rust = Rust(answering: try Contract.example("requests", "row"))
    let cases: [(CGFloat, String?)] = [(620, nil), (590, "thread-1")]
    for (height, row) in cases {
      let point = CGPoint(x: 200, y: height)
      let found = RowReply.row(at: point, in: host, from: Answers(ask: rust.ask))
      XCTAssertEqual(found?.id, row)
    }
    XCTAssertEqual(rust.told, [.findRow(place: Spot(CGPoint(x: 200, y: 590)))])
  }
}
