import SwiftUI
import XCTest

@testable import Crowbar

@MainActor
struct OpenSheet {
  enum Height: CaseIterable {
    case lowest, full
  }

  struct Pose: CustomStringConvertible {
    let height: Height
    let textSize: UIContentSizeCategory

    var description: String { "\(height) height, text \(textSize.rawValue)" }
  }

  private struct Refused: Error {
    let pose: String
  }

  let view: UIView
  private let window: UIWindow
  private let root: UIViewController

  var scroller: UIScrollView? { Self.scroller(under: view) }

  static func open(
    _ content: SheetContent,
    wearing look: Look,
    in pose: Pose
  ) async throws -> Self {
    let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
    let window = UIWindow(windowScene: try XCTUnwrap(scenes.first))
    window.traitOverrides.preferredContentSizeCategory = pose.textSize
    let root = UIViewController()
    window.rootViewController = root
    window.makeKeyAndVisible()
    let controller = controller(content, look: look)
    if pose.height == .full { controller.sheetPresentationController?.detents = [.large()] }
    try await present(controller, over: root, in: pose)
    window.layoutIfNeeded()
    let textSize = controller.traitCollection.preferredContentSizeCategory
    XCTAssertEqual(textSize, pose.textSize, "\(pose): the sheet has another text size")
    return Self(view: controller.view, window: window, root: root)
  }

  func close() {
    root.dismiss(animated: false)
    window.isHidden = true
  }

  private static func controller(
    _ content: SheetContent,
    look: Look
  ) -> UIViewController {
    let model = SheetModel(content, say: { _ in }, pick: { _ in }, close: {})
    let view = SheetView(model: model, art: SheetArt(look: look, symbols: SymbolShelf(.main)))
    let controller = UIHostingController(rootView: view)
    content.style.dress(controller, showing: view)
    return controller
  }

  private static func present(
    _ controller: UIViewController,
    over root: UIViewController,
    in pose: Pose
  ) async throws {
    try await withCheckedThrowingContinuation { (opened: CheckedContinuation<Void, any Error>) in
      root.present(controller, animated: false) { opened.resume() }
      guard root.presentedViewController !== controller else { return }
      opened.resume(throwing: Refused(pose: "\(pose)"))
    }
  }

  private static func scroller(under view: UIView) -> UIScrollView? {
    view as? UIScrollView ?? view.subviews.lazy.compactMap { scroller(under: $0) }.first
  }
}
