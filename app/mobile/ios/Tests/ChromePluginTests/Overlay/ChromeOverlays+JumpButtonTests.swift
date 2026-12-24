import UIKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

@available(iOS 26.0, *)
extension ChromeOverlays {
  private static let hiddenJumpBottom = 40.0

  fileprivate func showJump(
    owner: String,
    bottom: Double
  ) {
    applyJumpToLatest(JumpToLatestState(owner: owner, visible: true, bottom: bottom, label: "Jump"))
  }

  fileprivate func hideJump(owner: String) {
    applyJumpToLatest(
      JumpToLatestState(
        owner: owner,
        visible: false,
        bottom: Self.hiddenJumpBottom,
        label: "Jump"
      )
    )
  }
}

@available(iOS 26.0, *)
final class ChromeOverlaysJumpButtonTests: XCTestCase {
  private struct HideCase {
    let owner: String
    let alphaAfter: CGFloat
  }

  private let cases = [
    HideCase(owner: "chat", alphaAfter: 0),
    HideCase(owner: "ide", alphaAfter: 1),
  ]

  func testOnlyTheOwnerOfTheButtonCanHideIt() throws {
    for item in cases {
      let rig = OverlaysRig()
      rig.overlays.showJump(owner: "chat", bottom: 40)
      rig.overlays.hideJump(owner: item.owner)
      let view = try XCTUnwrap(rig.overlays.jumpButton)
      XCTAssertEqual(view.alpha, item.alphaAfter, item.owner)
    }
  }

  func testShowingTheButtonRevealsItAboveTheBottomGap() throws {
    let rig = OverlaysRig()
    let view = try XCTUnwrap(rig.overlays.jumpButton)
    XCTAssertTrue(view.isHidden)
    XCTAssertTrue(view.superview === rig.webview)
    let bottomGap = 100.0
    rig.overlays.showJump(owner: "chat", bottom: bottomGap)
    XCTAssertEqual(rig.model.jumpOwner, "chat")
    XCTAssertEqual(rig.model.jumpLabel, "Jump")
    XCTAssertFalse(view.isHidden)
    XCTAssertEqual(view.alpha, 1)
    XCTAssertEqual(view.center.x, rig.webview.bounds.midX)
    let bottom = OverlaysRig.height - CGFloat(bottomGap)
    XCTAssertEqual(view.center.y, bottom - GlassCircle.diameter / 2)
  }
}
