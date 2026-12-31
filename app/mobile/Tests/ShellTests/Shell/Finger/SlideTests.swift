import UIKit
import XCTest

@testable import Crowbar

final class SlideTests: XCTestCase {
  final class HeldPan: UIPanGestureRecognizer {
    var touches = 0
    private let held: UIGestureRecognizer.State
    private let now: CGPoint
    private let moved: CGPoint
    private let speed: CGPoint

    init(
      _ held: UIGestureRecognizer.State,
      at now: CGPoint = .zero,
      moved: CGPoint = .zero,
      speed: CGPoint = .zero
    ) {
      self.held = held
      self.now = now
      self.moved = moved
      self.speed = speed
      super.init(target: nil, action: nil)
    }

    override var state: UIGestureRecognizer.State {
      get { held }
      set {}
    }

    override var numberOfTouches: Int { touches }

    override func location(in view: UIView?) -> CGPoint { now }

    override func translation(in view: UIView?) -> CGPoint { moved }

    override func velocity(in view: UIView?) -> CGPoint { speed }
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
