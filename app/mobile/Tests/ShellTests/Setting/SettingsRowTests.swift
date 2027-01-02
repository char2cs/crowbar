import XCTest

@testable import Crowbar

final class SettingsRowTests: XCTestCase {
  private struct Case {
    let controls: [SettingsControl]
    let whole: String?
    let label: String?
  }

  private struct Large {
    let controls: [SettingsControl]
    let columns: [String]
    let beside: [SettingsControl]
    let below: [NamedControl]
  }

  func testARowWithAControlOfItsOwnIsPressedOnlyBesideIt() {
    let open = SettingsControl.open(OpenSetting(id: "open"))
    let readout = SettingsControl.readout(ReadoutSetting(text: "1.0"))
    let toggle = SettingsControl.toggle(
      SwitchSetting(id: "on", label: "On", isOn: true, enabled: true)
    )
    let cases = [
      Case(controls: [readout, open], whole: "open", label: nil),
      Case(controls: [toggle, open], whole: nil, label: "open"),
      Case(controls: [toggle], whole: nil, label: nil),
      Case(controls: [], whole: nil, label: nil),
    ]
    for item in cases {
      let row = row(item.controls)
      XCTAssertEqual(row.whole, item.whole)
      XCTAssertEqual(row.label, item.label)
    }
  }

  func testWithLargeTextTheArrowStaysBesideAndTheRestGoesUnderTheWords() {
    let open = SettingsControl.open(OpenSetting(id: "open"))
    let words = SettingsControl.readout(ReadoutSetting(text: "4 hosts"))
    let blank = SettingsControl.readout(ReadoutSetting(text: ""))
    let toggle = SettingsControl.toggle(
      SwitchSetting(id: "on", label: "On", isOn: true, enabled: true)
    )
    let under = { (name: String?, control: SettingsControl) in
      [NamedControl(name: name, control: control)]
    }
    let cases = [
      Large(controls: [open], columns: [], beside: [open], below: []),
      Large(controls: [words, open], columns: [], beside: [open], below: under(nil, words)),
      Large(controls: [toggle], columns: [], beside: [], below: under(nil, toggle)),
      Large(
        controls: [blank, toggle, open],
        columns: ["Tools", "Enabled"],
        beside: [open],
        below: under("Enabled", toggle)
      ),
    ]
    for item in cases {
      let row = row(item.controls)
      XCTAssertEqual(row.beside, item.beside)
      XCTAssertEqual(row.below(item.columns), item.below)
    }
  }

  private func row(_ controls: [SettingsControl]) -> SettingsRow {
    SettingsRow(
      id: "one",
      title: "One",
      detail: nil,
      icon: nil,
      tone: .neutral,
      controls: controls,
      menu: []
    )
  }
}
