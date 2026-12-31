import UIKit
import XCTest

@testable import Crowbar

final class GlassLayerTests: XCTestCase {
  @MainActor
  func testItLiesOverWebPagesAndTakesOnlyTheTouchesOfItsGlass() {
    let stage = Stage.lit()
    let layer = GlassLayer(over: stage.view)
    let page = UIView(frame: stage.view.bounds)
    stage.view.addSubview(page)
    let glass = UIView(frame: CGRect(x: 100, y: 100, width: 100, height: 44))
    layer.addSubview(glass)
    XCTAssertGreaterThan(layer.layer.zPosition, page.layer.zPosition)
    XCTAssertIdentical(layer.hitTest(CGPoint(x: 150, y: 120), with: nil), glass)
    XCTAssertNil(layer.hitTest(CGPoint(x: 50, y: 120), with: nil))
  }
}
