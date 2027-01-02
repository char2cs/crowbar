import AVFoundation
import UIKit
import XCTest

@testable import Crowbar

final class InterfaceTests: XCTestCase {
  private struct Case {
    let access: AVAuthorizationStatus
    let steps: [String]
    let told: [Message]
  }

  @MainActor
  func testRustIsToldTheSurroundingsAtOnceAndTheWindowTakesTheLook() throws {
    let stage = Stage.lit()
    let rust = Rust()
    let look: LookRequest = try Contract.read("requests", "look")
    let interface = interface(on: stage, HandCamera(access: .denied), rust)
    XCTAssertEqual(rust.told, [.surroundings(Surroundings(around: stage.view))])
    interface.follow(look)
    for glass: UIView in [interface.capsule, interface.notes, interface.header] {
      XCTAssertEqual(glass.tintColor, look.colors.text.ink)
    }
    XCTAssertEqual(stage.window.overrideUserInterfaceStyle, .dark)
  }

  @MainActor
  func testTheMainButtonsOverTheAppWearTheColorThatStandsOnTheAccent() throws {
    let stage = Stage.lit()
    let interface = interface(on: stage, HandCamera(access: .denied), Rust())
    let look: LookRequest = try Contract.read("requests", "look")
    let table = Table(interface)
    try table.draw(Contract.example("requests", "keys"))()
    let row = try XCTUnwrap(stage.view.subviews.lazy.compactMap { $0 as? KeyRow }.first)
    interface.follow(look)
    let before = words(in: row)
    try table.draw(Contract.example("requests", "keys"))()
    let ink = look.colors.onAccent.ink
    XCTAssertEqual(before, [nil, ink])
    XCTAssertEqual(words(in: row), [nil, ink])
    XCTAssertEqual(interface.running.controls.words.textColor, ink)
  }

  @MainActor
  func testRustOpensAndClosesTheCameraAndHearsThatItIsRefused() async throws {
    let cases = [
      Case(access: .denied, steps: ["stop"], told: [.cameraRefused]),
      Case(access: .authorized, steps: ["start", "stop"], told: []),
    ]
    for item in cases {
      let (stage, rust, hand) = (Stage.lit(), Rust(), HandCamera(access: item.access))
      let interface = interface(on: stage, hand, rust)
      let (table, camera, told) = (Table(interface), interface.camera, rust.told)
      try table.draw(Contract.example("requests", "camera"))()
      await camera.opening?.value
      XCTAssertEqual(rust.told, told + item.told)
      XCTAssertEqual(camera.view.isHidden, !item.told.isEmpty)
      try table.draw(Contract.example("requests", "closeCamera"))()
      XCTAssertEqual(hand.steps, item.steps)
      XCTAssertTrue(camera.view.isHidden)
    }
  }

  @MainActor
  func testClosingWhatIsOpenClosesTheMenusToo() throws {
    let stage = Stage.lit()
    let interface = interface(on: stage, HandCamera(access: .denied), Rust())
    let row = HandMenu(delegate: interface.rows)
    stage.view.addInteraction(row)
    let table = Table(interface)
    try table.draw(Contract.example("requests", "menu"))()
    let anchor = try XCTUnwrap(stage.view.subviews.lazy.compactMap { $0 as? MenuAnchor }.first)
    XCTAssertTrue(anchor.isEnabled)
    XCTAssertEqual(row.dismissals, 0)
    try table.draw(Contract.example("requests", "closeSheets"))()
    XCTAssertFalse(anchor.isEnabled)
    XCTAssertEqual(row.dismissals, 1)
  }

  @MainActor
  func testOnlyADockedKeyboardMakesRoomAndWithoutOneThereIsNone() {
    let stage = Stage.lit()
    let interface = interface(on: stage, HandCamera(access: .denied), Rust())
    XCTAssertFalse(stage.view.keyboardLayoutGuide.followsUndockedKeyboard)
    XCTAssertFalse(stage.view.keyboardLayoutGuide.usesBottomSafeArea)
    XCTAssertTrue(interface.keyboard.pull.view === stage.view)
  }

  @MainActor
  func testTheCameraStandsUnderTheHeaderAndOverTheRunningCard() throws {
    let stage = Stage.lit()
    let interface = interface(on: stage, HandCamera(access: .denied), Rust())
    let layers: [UIView] = [
      interface.running, interface.camera.view, interface.header, interface.capsule,
      interface.notes,
    ]
    let places = try layers.map { try XCTUnwrap(stage.view.subviews.firstIndex(of: $0)) }
    XCTAssertEqual(places, places.sorted())
  }

  @MainActor
  func testTheRaisedCardLiesOverTheHeaderAndUnderWhatSpeaksToThePerson() throws {
    let stage = Stage.lit()
    let interface = interface(on: stage, HandCamera(access: .denied), Rust())
    interface.running.settle(to: .raised)
    let layers: [UIView] = [
      interface.header, interface.running, interface.capsule, interface.notes,
    ]
    let places = try layers.map { try XCTUnwrap(stage.view.subviews.firstIndex(of: $0)) }
    XCTAssertEqual(places, places.sorted())
    XCTAssertEqual(interface.running.layer.zPosition, interface.header.layer.zPosition)
  }

  @MainActor
  private func words(in row: KeyRow) -> [UIColor?] {
    let keys = row.subviews.compactMap { $0 as? UIStackView }.flatMap(\.arrangedSubviews)
    return keys.map { ($0 as? UIButton)?.configuration?.baseForegroundColor }
  }

  @MainActor
  private func interface(
    on stage: Stage,
    _ hand: HandCamera,
    _ rust: Rust
  ) -> Interface {
    Interface(
      in: stage.window,
      host: stage.host,
      camera: hand.source,
      wire: Wire(ask: rust.ask, say: rust.say)
    )
  }
}
