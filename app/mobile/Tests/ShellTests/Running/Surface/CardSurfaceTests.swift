import UIKit
import XCTest

@testable import Crowbar

final class CardSurfaceTests: XCTestCase {
  @MainActor
  func testGlassFillsItAndTheGroundOnItTurnsSolidAsItRises() {
    let surface = CardSurface(frame: .zero)
    surface.frame = CGRect(x: 10, y: 100, width: 380, height: 300)
    surface.layoutIfNeeded()
    XCTAssertTrue(surface.glass.effect is UIGlassEffect)
    XCTAssertEqual(surface.glass.frame, surface.bounds)
    XCTAssertEqual(surface.ground.frame, surface.bounds)
    XCTAssertTrue(surface.shadow.frame.contains(surface.bounds))
    XCTAssertEqual(surface.accessibilityLabel, "Working")
    XCTAssertEqual(surface.accessibilityIdentifier, "running")
    let cases: [(CGFloat, CGFloat)] = [(0, 0.92), (0.5, 0.96), (1, 1), (1.04, 1), (-0.01, 0.92)]
    for (progress, alpha) in cases {
      surface.fill(progress)
      XCTAssertEqual(surface.ground.alpha, alpha, accuracy: 0.001, "\(progress)")
    }
  }
}
