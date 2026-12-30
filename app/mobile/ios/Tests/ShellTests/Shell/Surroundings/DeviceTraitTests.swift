import UIKit
import XCTest

@testable import Crowbar

final class DeviceTraitTests: XCTestCase {
  private struct Case {
    let trait: DeviceTrait
    let device: UITraitCollection
    let isOn: Bool
  }

  func testTheTraitsAreThoseOfTheContract() throws {
    let names = Set(DeviceTrait.allCases.map(\.rawValue))
    XCTAssertEqual(names, try Contract.names("deviceTraits"))
  }

  @MainActor
  func testATraitIsOnWhenTheDeviceSaysSo() {
    let cases = [
      Case(trait: .boldText, device: UITraitCollection(legibilityWeight: .bold), isOn: true),
      Case(trait: .boldText, device: UITraitCollection(legibilityWeight: .regular), isOn: false),
      Case(
        trait: .increasedContrast,
        device: UITraitCollection(accessibilityContrast: .high),
        isOn: true
      ),
      Case(
        trait: .increasedContrast,
        device: UITraitCollection(accessibilityContrast: .normal),
        isOn: false
      ),
    ]
    for item in cases {
      XCTAssertEqual(item.trait.isOn(item.device), item.isOn, item.trait.rawValue)
    }
  }
}
