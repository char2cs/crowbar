import SwiftUI
import XCTest

@testable import Crowbar

final class BusyStyleTests: XCTestCase {
  @MainActor
  func testWhatTurnsHasTheColorOfTheTextAndNeverTheOneOfTheButtons() throws {
    let text = UIColor(red: 0, green: 0, blue: 1, alpha: 1)
    let stage = Stage.lit()
    let page = ProgressView().progressViewStyle(BusyStyle(ink: Color(uiColor: text))).tint(.red)
    let controller = UIHostingController(rootView: page)
    controller.view.frame = stage.view.bounds
    stage.window.rootViewController = controller
    stage.window.makeKeyAndVisible()
    stage.window.layoutIfNeeded()
    let mark = try XCTUnwrap(mark(under: controller.view))
    XCTAssertEqual(channels(of: mark.color), channels(of: text))
  }

  @MainActor
  private func mark(under view: UIView) -> UIActivityIndicatorView? {
    view as? UIActivityIndicatorView
      ?? view.subviews.lazy.compactMap { self.mark(under: $0) }.first
  }

  private func channels(of color: UIColor?) -> [CGFloat] {
    let parts = color?.resolvedColor(with: .current).cgColor.components ?? []
    return parts.map { ($0 * 255).rounded() }
  }
}
