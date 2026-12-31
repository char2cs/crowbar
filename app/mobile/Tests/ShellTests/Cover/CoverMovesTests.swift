import UIKit
import XCTest

@testable import Crowbar

final class CoverMovesTests: XCTestCase {
  @MainActor
  func testWhatIOSRefusesIsSeenAtOnceAndNobodyWaitsForIt() {
    let (nowhere, cover) = (UIViewController(), UIViewController())
    CoverMoves.animated.present(cover, nowhere) { XCTFail("There is no window") }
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
