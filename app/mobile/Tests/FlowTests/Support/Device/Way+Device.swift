import UIKit

extension Way {
  var device: UIDeviceOrientation {
    switch self {
    case .upright: .portrait
    case .upsideDown: .portraitUpsideDown
    case .left: .landscapeLeft
    case .right: .landscapeRight
    }
  }
}
