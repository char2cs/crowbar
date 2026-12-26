import UIKit
import XCTest

@testable import tauri_plugin_crowbar_chrome

@available(iOS 26.0, *)
final class ChromeOverlaysTests: XCTestCase {
  func testTheSettingsPageIsBuiltOnceAndReused() {
    let rig = OverlaysRig()
    let first = rig.overlays.settingsPage()
    XCTAssertTrue(rig.overlays.settingsPage() === first)
  }

  func testAppliedTabsReachTheirModel() throws {
    let rig = OverlaysRig()
    let tab = ##"{"id":"a","title":"A","kind":"file","active":true,"dirty":false,"closable":true}"##
    let state = try decode(TabsState.self, #"{"tabs":[\#(tab)],"newTabActions":[]}"#)
    rig.overlays.applyTabs(state)
    XCTAssertEqual(rig.overlays.tabs.state, state)
  }
}
