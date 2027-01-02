import UIKit
import XCTest

@testable import Crowbar

final class CardSpringTests: XCTestCase {
  @MainActor
  func testASpringHasTheChangeStandingAtOnce() {
    let view = UIView()
    CardSpring.settle { view.frame.size.height = 40 }
    XCTAssertEqual(view.frame.height, 40)
  }

  @MainActor
  func testFadedAPictureOfTheWholeScreenLeavesOverTheNewOneAndNothingMoves() throws {
    let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
    let window = UIWindow(windowScene: try XCTUnwrap(scenes.first, "no window scene"))
    let root = UIViewController()
    window.rootViewController = root
    window.makeKeyAndVisible()
    defer { window.isHidden = true }
    let view = UIView(frame: CGRect(x: 0, y: 0, width: 100, height: 100))
    view.backgroundColor = .red
    let part = UIView()
    view.addSubview(part)
    root.view.addSubview(view)
    commit(window)
    _ = try XCTUnwrap(view.window, "the view is in no window")
    _ = try XCTUnwrap(root.view.snapshotView(afterScreenUpdates: false), "no picture of the screen")
    CardSpring.fade(on: view) {
      part.frame = CGRect(x: 0, y: 30, width: 10, height: 10)
    }
    XCTAssertEqual(part.frame.minY, 30)
    XCTAssertFalse(part.layer.animationKeys()?.contains("position") ?? false)
    XCTAssertEqual(root.view.subviews.count, 2)
    XCTAssertEqual(root.view.subviews.last?.isUserInteractionEnabled, false)
    XCTAssertEqual(root.view.subviews.last?.frame, root.view.bounds)
  }

  @MainActor
  private func commit(_ window: UIWindow) {
    _ = UIGraphicsImageRenderer(bounds: window.bounds)
      .image { _ in window.drawHierarchy(in: window.bounds, afterScreenUpdates: true) }
  }
}
