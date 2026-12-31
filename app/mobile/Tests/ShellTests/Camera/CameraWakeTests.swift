import AVFoundation
import XCTest

@testable import Crowbar

final class CameraWakeTests: XCTestCase {
  private struct Case {
    let name: Notification.Name
    let error: AVError?
    let wakes: Int
  }

  @MainActor
  func testTheCameraWakesAfterAnInterruptionAndAfterTheMediaServicesWereReset() {
    let ended = AVCaptureSession.interruptionEndedNotification
    let failed = AVCaptureSession.runtimeErrorNotification
    let cases = [
      Case(name: ended, error: nil, wakes: 1),
      Case(name: failed, error: AVError(.mediaServicesWereReset), wakes: 1),
      Case(name: failed, error: AVError(.unknown), wakes: 0),
    ]
    for item in cases {
      let (center, session) = (NotificationCenter(), NSObject())
      var woken = 0
      let wake = CameraWake(of: session, from: center) { woken += 1 }
      let info = item.error.map { [AVCaptureSessionErrorKey: $0] }
      center.post(name: item.name, object: NSObject(), userInfo: info)
      center.post(name: item.name, object: session, userInfo: info)
      withExtendedLifetime(wake) { XCTAssertEqual(woken, item.wakes) }
    }
  }
}
