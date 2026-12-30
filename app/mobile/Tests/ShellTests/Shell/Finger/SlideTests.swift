import UIKit
import XCTest

@testable import Crowbar

final class SlideTests: XCTestCase {
  final class HeldPan: UIPanGestureRecognizer {
    private let held: UIGestureRecognizer.State
    private let now: CGPoint
    private let moved: CGPoint

    init(
      _ held: UIGestureRecognizer.State,
      at now: CGPoint = .zero,
      moved: CGPoint = .zero
    ) {
      self.held = held
      self.now = now
      self.moved = moved
      super.init(target: nil, action: nil)
    }

    override var state: UIGestureRecognizer.State {
      get { held }
      set {}
    }

    override func location(in view: UIView?) -> CGPoint { now }

    override func translation(in view: UIView?) -> CGPoint { moved }
  }

  @MainActor
  func testASlideKnowsWhereItIsAndHowFarItWent() {
    let moved = CGPoint(x: 120, y: -4)
    let now = CGPoint(x: 149, y: 400)
    let slide = Slide(HeldPan(.changed, at: now, moved: moved), in: UIView())
    XCTAssertEqual(slide?.place, Spot(now))
    XCTAssertEqual(slide?.travelled, Spot(moved))
  }
}
