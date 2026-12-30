import SwiftUI
import XCTest

@testable import Crowbar

final class SheetTopTests: XCTestCase {
  @MainActor
  func testTheTitleIsTheTitleOfThePage() {
    let stage = Stage.lit()
    let page = NavigationStack { Color.clear.modifier(SheetTop(title: "Model", close: nil)) }
    let controller = UIHostingController(rootView: page)
    controller.view.frame = stage.view.bounds
    stage.window.rootViewController = controller
    stage.window.makeKeyAndVisible()
    stage.window.layoutIfNeeded()
    XCTAssertEqual(title(under: controller.view), "Model")
  }

  @MainActor
  private func title(under view: UIView) -> String? {
    (view as? UINavigationBar)?.topItem?.title
      ?? view.subviews.lazy.compactMap { self.title(under: $0) }.first
  }
}
