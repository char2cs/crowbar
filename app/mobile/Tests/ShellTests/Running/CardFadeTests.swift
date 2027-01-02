import UIKit
import XCTest

@testable import Crowbar

final class CardFadeTests: XCTestCase {
  func testWhatLeavesIsGoneBeforeWhatComesBegins() {
    let cases: [(CGFloat, CGFloat, CGFloat)] = [
      (0, 1, 0), (0.25, 0.5, 0), (0.5, 0, 0), (0.75, 0, 0.5), (1, 0, 1),
    ]
    for (raised, early, late) in cases {
      XCTAssertEqual(CardFade.early(raised), early, accuracy: 0.001, "\(raised)")
      XCTAssertEqual(CardFade.late(raised), late, accuracy: 0.001, "\(raised)")
    }
  }

  @MainActor
  func testOutsideAnAnimationItIsThereAtOnce() {
    let view = UIView()
    for alpha: CGFloat in [0, 1, 0.5] {
      CardFade.set(view, to: alpha)
      XCTAssertEqual(view.alpha, alpha, accuracy: 0.001)
    }
  }
}
