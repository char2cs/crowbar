import UIKit
import XCTest

@testable import Crowbar

final class CoverMovesTests: XCTestCase {
  private static let patience: TimeInterval = 10

  @MainActor
  func testWhatIOSRefusesIsDroppedAndNobodyWaitsForIt() async {
    let (nowhere, cover) = (UIViewController(), UIViewController())
    let dropped = expectation(description: "iOS lets go of what it will never show")
    let end = { CoverEnd { if $0 == .dropped { dropped.fulfill() } } }
    CoverMoves.animated.present(cover, nowhere, end().reach)
    await fulfillment(of: [dropped], timeout: Self.patience)
    XCTAssertNil(nowhere.presentedViewController)
    XCTAssertFalse(CoverMoves.animated.wait(nowhere) { XCTFail("Nothing moves") })
  }

  @MainActor
  func testTheNextStepComesAfterTheOneThatIsRunning() async {
    var steps: [String] = []
    CoverMoves.animated.next { steps.append("next") }
    steps.append("running")
    await Task {}.value
    XCTAssertEqual(steps, ["running", "next"])
  }
}
