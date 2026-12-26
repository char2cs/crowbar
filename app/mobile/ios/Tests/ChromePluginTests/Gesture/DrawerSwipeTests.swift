import UIKit
import WebKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

final class DrawerSwipeTests: XCTestCase {
  private enum Owner { case insideWebview, outside }

  private struct Case {
    let owner: Owner
    let required: Bool
  }

  private let cases = [
    Case(owner: .insideWebview, required: true),
    Case(owner: .outside, required: false),
  ]

  private func makeSwipe(
    host: UIView,
    webview: WKWebView
  ) -> DrawerSwipe {
    host.addSubview(webview)
    return DrawerSwipe(
      host: host,
      webview: webview,
      target: host,
      action: #selector(UIView.layoutIfNeeded)
    )
  }

  func testThePanIsInstalledOnTheHostAndIgnoredUntilATouchIsClaimed() {
    let host = UIView(frame: OverlaysRig.screen)
    let swipe = makeSwipe(host: host, webview: WKWebView())
    XCTAssertTrue(host.gestureRecognizers?.contains(swipe.pan) ?? false)
    XCTAssertTrue(swipe.pan.delegate === swipe)
    XCTAssertFalse(swipe.gestureRecognizerShouldBegin(swipe.pan))
  }

  func testOnlyPansInsideTheWebviewMustFailBeforeTheDrawerPans() {
    for item in cases {
      let host = UIView(frame: OverlaysRig.screen)
      let webview = WKWebView()
      let swipe = makeSwipe(host: host, webview: webview)
      let other = UIPanGestureRecognizer()
      let view = UIView()
      view.addGestureRecognizer(other)
      switch item.owner {
      case .insideWebview: webview.addSubview(view)
      case .outside: host.addSubview(view)
      }
      let required = swipe.gestureRecognizer(swipe.pan, shouldBeRequiredToFailBy: other)
      XCTAssertEqual(required, item.required)
    }
  }
}
