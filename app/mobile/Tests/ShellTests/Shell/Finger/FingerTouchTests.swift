import UIKit
import XCTest

@testable import Crowbar

final class FingerTouchTests: XCTestCase {
  @MainActor
  func testAFingerKnowsHowFarTheContentUnderItCanStillScroll() {
    let screen = CGRect(x: 0, y: 0, width: 400, height: 800)
    let host = UIView(frame: screen)
    let scroller = UIScrollView(frame: CGRect(x: 0, y: 0, width: 400, height: 100))
    scroller.contentInsetAdjustmentBehavior = .never
    scroller.contentSize = CGSize(width: 1000, height: 100)
    scroller.contentOffset = CGPoint(x: 150, y: 0)
    host.addSubview(scroller)
    let reach = { (height: CGFloat) in
      FingerTouch(at: CGPoint(x: 200, y: height), movement: .zero, in: host).across
    }
    XCTAssertEqual(reach(50), Reach(before: 150, after: 450))
    XCTAssertEqual(reach(500), Reach(before: 0, after: 0))
    scroller.isScrollEnabled = false
    XCTAssertEqual(reach(50), Reach(before: 0, after: 0))
  }
}
