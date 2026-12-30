import AVFoundation
import UIKit
import XCTest

@testable import Crowbar

final class CameraTests: XCTestCase {
  @MainActor
  private final class HandCamera {
    let access: AVAuthorizationStatus
    var allows = true
    var runs = true
    var whileAsking: () -> Void = {}
    private(set) var steps: [String] = []
    private(set) var read: CameraSource.Read = { _ in }

    init(access: AVAuthorizationStatus) {
      self.access = access
    }

    var source: CameraSource {
      CameraSource(
        access: { self.access },
        ask: { self.ask() },
        start: { self.start(read: $1) },
        stop: { self.steps.append("stop") }
      )
    }

    private func ask() -> Bool {
      steps.append("ask")
      whileAsking()
      return allows
    }

    private func start(read: @escaping CameraSource.Read) -> Bool {
      steps.append("start")
      self.read = read
      return runs
    }
  }

  private struct Case {
    let access: AVAuthorizationStatus
    let allows: Bool
    let runs: Bool
    let steps: [String]
    let told: [Message]
  }

  private static let request = CameraRequest(
    frame: Frame(left: 16, top: 116, width: 370, height: 404),
    target: Frame(left: 83, top: 200, width: 236, height: 236),
    corner: 44,
    ink: Tint(red: 1, green: 1, blue: 1, alpha: 1)
  )

  @MainActor
  func testEveryAnswerAboutPermissionLeadsToThePictureOrToRust() async {
    let refused: [Message] = [.cameraRefused]
    let cases = [
      Case(access: .authorized, allows: false, runs: true, steps: ["start"], told: []),
      Case(access: .notDetermined, allows: true, runs: true, steps: ["ask", "start"], told: []),
      Case(access: .notDetermined, allows: false, runs: true, steps: ["ask"], told: refused),
      Case(access: .denied, allows: true, runs: true, steps: [], told: refused),
      Case(access: .restricted, allows: true, runs: true, steps: [], told: refused),
      Case(access: .authorized, allows: true, runs: false, steps: ["start"], told: refused),
    ]
    for item in cases {
      let (hand, rust) = (HandCamera(access: item.access), Rust())
      hand.allows = item.allows
      hand.runs = item.runs
      let camera = Camera(in: Stage.lit().view, source: hand.source, say: rust.say)
      camera.show(Self.request)
      camera.show(Self.request)
      await camera.opening?.value
      XCTAssertEqual(hand.steps, item.steps)
      XCTAssertEqual(rust.told, item.told)
      XCTAssertEqual(camera.view.isHidden, !item.told.isEmpty)
    }
  }

  @MainActor
  func testACodeIsToldOnceForAsLongAsItIsInSight() async {
    let (hand, rust) = (HandCamera(access: .authorized), Rust())
    let camera = Camera(in: Stage.lit().view, source: hand.source, say: rust.say)
    camera.show(Self.request)
    await camera.opening?.value
    let steps: [(Set<String>, [String])] = [
      (["one"], ["one"]), (["one"], []), (["one", "two"], ["two"]), ([], []), (["one"], ["one"]),
    ]
    for (texts, told) in steps {
      let before = rust.told.count
      hand.read(texts)
      XCTAssertEqual(Array(rust.told.dropFirst(before)), told.map { .readCode(text: $0) })
    }
    camera.close()
    let before = rust.told.count
    hand.read(["late"])
    XCTAssertEqual(rust.told.count, before)
    XCTAssertEqual(hand.steps, ["start", "stop"])
    XCTAssertTrue(camera.view.isHidden)
  }

  @MainActor
  func testACameraThatIsClosedWhileOneIsAskedNeverStarts() async {
    let (hand, rust) = (HandCamera(access: .notDetermined), Rust())
    let camera = Camera(in: Stage.lit().view, source: hand.source, say: rust.say)
    hand.whileAsking = { [weak camera] in camera?.close() }
    camera.show(Self.request)
    await camera.opening?.value
    XCTAssertEqual(hand.steps, ["ask", "stop"])
    XCTAssertEqual(rust.told, [])
    hand.whileAsking = {}
    camera.show(Self.request)
    await camera.opening?.value
    XCTAssertEqual(hand.steps, ["ask", "stop", "ask", "start"])
    XCTAssertFalse(camera.view.isHidden)
  }
}
