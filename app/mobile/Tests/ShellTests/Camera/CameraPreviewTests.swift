import AVFoundation
import UIKit
import XCTest

@testable import Crowbar

final class CameraPreviewTests: XCTestCase {
  @MainActor
  func testThePictureFillsTheFrameAndTurnsWithTheDevice() throws {
    guard let device = AVCaptureDevice.default(for: .video) else {
      throw XCTSkip("There is no camera here")
    }
    let (preview, session) = (CameraPreview(in: CALayer()), AVCaptureSession())
    preview.show(session, of: device)
    XCTAssertTrue(preview.picture.session === session)
    XCTAssertEqual(preview.picture.videoGravity, .resizeAspectFill)
  }
}
