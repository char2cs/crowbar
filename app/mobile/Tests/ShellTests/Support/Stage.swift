import UIKit

@testable import Crowbar

@MainActor
struct Stage {
  private static let width: CGFloat = 400
  private static let height: CGFloat = 800

  let window: UIWindow
  let host: HandController

  var view: UIView { host.view }

  static func lit() -> Self {
    let frame = CGRect(x: 0, y: 0, width: width, height: height)
    let window = UIWindow(frame: frame)
    let host = HandController()
    window.rootViewController = host
    host.view.frame = frame
    window.addSubview(host.view)
    return Self(window: window, host: host)
  }

  func size(_ category: UIContentSizeCategory) {
    window.isHidden = false
    window.traitOverrides.preferredContentSizeCategory = category
    window.updateTraitsIfNeeded()
    window.layoutIfNeeded()
  }
}
