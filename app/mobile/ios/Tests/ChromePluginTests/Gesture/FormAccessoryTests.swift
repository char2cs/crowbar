import UIKit
import WebKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

final class FormAccessoryTests: XCTestCase {
  private let suffix = "_CrowbarNoFormBar"

  private func contentView(of webview: WKWebView) -> UIView? {
    webview.scrollView.subviews.first { NSStringFromClass(type(of: $0)).hasPrefix("WKContent") }
  }

  func testHidingSwapsTheContentClassForOneWithoutAnAccessoryBar() throws {
    let webview = WKWebView()
    FormAccessory.hide(in: webview)
    let content = try XCTUnwrap(contentView(of: webview))
    XCTAssertTrue(NSStringFromClass(type(of: content)).hasSuffix(suffix))
    XCTAssertNil(content.inputAccessoryView)
  }

  func testHidingTwiceKeepsTheSameClass() throws {
    let webview = WKWebView()
    FormAccessory.hide(in: webview)
    let first = NSStringFromClass(type(of: try XCTUnwrap(contentView(of: webview))))
    FormAccessory.hide(in: webview)
    let second = NSStringFromClass(type(of: try XCTUnwrap(contentView(of: webview))))
    XCTAssertEqual(first, second)
  }
}
