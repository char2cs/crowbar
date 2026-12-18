import SwiftUI
import UIKit
import WebKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

final class HostedPageTests: XCTestCase {
  func testTheHostedWebviewIsMountedInsideTheHostingView() {
    let page = WKWebView()
    let host = UIHostingController(rootView: HostedPage(page: page))
    let window = UIWindow(frame: OverlaysRig.screen)
    window.rootViewController = host
    window.isHidden = false
    host.view.layoutIfNeeded()
    XCTAssertTrue(page.isDescendant(of: host.view))
  }
}
