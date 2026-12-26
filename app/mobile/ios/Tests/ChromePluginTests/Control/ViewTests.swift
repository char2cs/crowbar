import SwiftUI
import XCTest

@testable import tauri_plugin_crowbar_chrome

@available(iOS 26.0, *)
final class ViewTests: XCTestCase {
  private let cases: [AnyView] = [
    AnyView(Text("Crowbar").crowbarHeading(size: 24, relativeTo: .title)),
    AnyView(Text("Crowbar").crowbarUI(.callout, weight: .semibold)),
    AnyView(List { Text("Crowbar") }.nativeList(nil)),
  ]

  func testEveryViewHelperRendersContent() {
    for content in cases {
      let host = UIHostingController(rootView: content)
      let size = host.view.sizeThatFits(CGSize(width: 300, height: 300))
      XCTAssertGreaterThan(size.height, 0)
    }
  }
}
