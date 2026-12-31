import AVFoundation
import UIKit
import XCTest

@testable import Crowbar

final class PhoneCameraTests: XCTestCase {
  @MainActor
  func testAPhoneWithoutACameraSaysThatItCannotStart() async throws {
    guard AVCaptureDevice.default(for: .video) == nil else {
      throw XCTSkip("There is a camera here")
    }
    let source = PhoneCamera().source
    let runs = await source.start(CameraPreview(in: CALayer())) { _ in
      XCTFail("Nothing can be read")
    }
    XCTAssertFalse(runs)
    source.stop()
  }
}
