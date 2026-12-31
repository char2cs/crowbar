import UIKit
import XCTest

@testable import Crowbar

final class SlideTests: XCTestCase {
  final class HeldPan: UIPanGestureRecognizer {
    var touches = 0
    var held: UIGestureRecognizer.State
    private let now: CGPoint
    var moved: CGPoint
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
    let covered = CGPoint(x: 10, y: 1)
    let pan = HeldPan(.changed, at: now, moved: moved)
    let slide = Slide(pan, after: covered, in: UIView())
    XCTAssertEqual(slide?.place, Spot(now))
    XCTAssertEqual(slide?.travelled, Spot(CGPoint(x: 130, y: -3)))
  }
}
