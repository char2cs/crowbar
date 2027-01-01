import UIKit
import XCTest

@testable import Crowbar

final class GlassLayerTests: XCTestCase {
  private final class Surface: UIView {
    private(set) var phases = 0

    override func touchesBegan(
      _ touches: Set<UITouch>,
      with event: UIEvent?
    ) { phases += 1 }

    override func touchesMoved(
      _ touches: Set<UITouch>,
      with event: UIEvent?
    ) { phases += 1 }

    override func touchesEnded(
      _ touches: Set<UITouch>,
      with event: UIEvent?
    ) { phases += 1 }

    override func touchesCancelled(
      _ touches: Set<UITouch>,
      with event: UIEvent?
    ) { phases += 1 }
  }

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
    layer.frame.size.width = 120
    XCTAssertNil(layer.hitTest(CGPoint(x: 150, y: 120), with: nil))
    glass.isHidden = true
    XCTAssertNil(layer.hitTest(CGPoint(x: 110, y: 120), with: nil))
  }

  @MainActor
  func testATouchOnGlassNeverReachesTheSurfaceUnderIt() {
    let surface = Surface(frame: CGRect(x: 0, y: 0, width: 400, height: 800))
    let bare = UIView()
    surface.addSubview(bare)
    let glass = UIView()
    GlassLayer(over: surface).addSubview(glass)
    for (touched, phases) in [(glass, 0), (bare, 4)] {
      touched.touchesBegan([UITouch()], with: nil)
      touched.touchesMoved([UITouch()], with: nil)
      touched.touchesEnded([UITouch()], with: nil)
      touched.touchesCancelled([UITouch()], with: nil)
      XCTAssertEqual(surface.phases, phases)
    }
  }
}
