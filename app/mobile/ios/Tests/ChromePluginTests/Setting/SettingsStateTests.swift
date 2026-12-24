import XCTest

@testable import tauri_plugin_crowbar_chrome

final class SettingsStateTests: XCTestCase {
  func testTheRequestedPageOpensOnlyWhenItIsListed() {
    let general = SettingsPageItem(id: "general", label: "General", icon: "gear")
    let hosts = SettingsPageItem(id: "hosts", label: "Hosts", icon: "cloud")
    let cases: [(requested: String?, path: [SettingsRoute])] = [
      ("general", [.page(id: "general", label: "General")]),
      ("hosts", []),
      ("gone", []),
      (nil, []),
    ]
    for (requested, path) in cases {
      let state = SettingsState(
        open: true,
        theme: "crowbar",
        themes: [],
        pages: [hosts, general],
        page: requested
      )
      XCTAssertEqual(state.listedPages, [general])
      XCTAssertEqual(state.requestedPath, path, requested ?? "none")
    }
  }
}
