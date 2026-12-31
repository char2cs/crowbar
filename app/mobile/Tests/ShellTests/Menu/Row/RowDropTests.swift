import UIKit
import XCTest

@testable import Crowbar

final class RowDropTests: XCTestCase {
  func testTheOperationsAreThoseOfTheContract() throws {
    let known = Set(RowDrop.Operation.allCases.map(\.rawValue))
    XCTAssertEqual(known, try Contract.names("dropOperations"))
  }

  @MainActor
  func testWhatRustSaysIsProposedAndSilenceCancels() throws {
    let cases: [(Data, UIDropOperation, Bool)] = [
      (try Contract.example("requests", "drop"), .move, true),
      (Data(#"{"kind":"drop","operation":"forbidden","frame":null}"#.utf8), .forbidden, false),
      (Data(), .cancel, false),
    ]
    for (answer, proposed, isFramed) in cases {
      let rust = Rust(answering: answer)
      let drop = RowDrop.answer(to: .findElements, from: Answers(ask: rust.ask, log: { _, _ in }))
      XCTAssertEqual(drop.proposed, proposed)
      XCTAssertEqual(drop.frame != nil, isFramed)
    }
  }
}
