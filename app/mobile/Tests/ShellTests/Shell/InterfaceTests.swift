import UIKit
import XCTest

@testable import Crowbar

final class InterfaceTests: XCTestCase {
  @MainActor
  func testRustIsToldTheSurroundingsAtOnceAndTheWindowTakesTheLook() throws {
    let stage = Stage.lit()
    let rust = Rust()
    let look: LookRequest = try Contract.read("requests", "look")
    let interface = Interface(in: stage.window, host: stage.host, ask: rust.ask, say: rust.say)
    XCTAssertEqual(rust.told, [.surroundings(Surroundings(around: stage.view))])
    interface.follow(look)
    XCTAssertEqual(interface.header.tintColor, look.colors.text.ink)
    XCTAssertEqual(stage.window.overrideUserInterfaceStyle, .dark)
  }
}
