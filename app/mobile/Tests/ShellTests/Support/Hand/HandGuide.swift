import UIKit

@MainActor
struct HandGuide {
  let guide = UILayoutGuide()
  private let host: UIView
  private let height: NSLayoutConstraint

  init(in host: UIView) {
    self.host = host
    host.addLayoutGuide(guide)
    height = guide.heightAnchor.constraint(equalToConstant: 0)
    NSLayoutConstraint.activate([
      guide.bottomAnchor.constraint(equalTo: host.bottomAnchor), height,
    ])
  }

  func cover(_ covered: CGFloat) {
    height.constant = covered
    settle()
  }

  func settle() {
    host.layoutIfNeeded()
  }
}
