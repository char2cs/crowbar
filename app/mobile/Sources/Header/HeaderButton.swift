import UIKit

@MainActor
final class HeaderButton {
  private static func glass() -> UIButton.Configuration {
    var glass = UIButton.Configuration.glass()
    glass.cornerStyle = .capsule
    return glass
  }

  let button: UIButton
  private let symbols: SymbolShelf
  private var images: [String: UIImageView] = [:]

  init(
    in host: UIView,
    symbols: SymbolShelf,
    say: @escaping Message.Say
  ) {
    self.symbols = symbols
    let press = UIAction { action in
      guard let id = (action.sender as? UIButton)?.accessibilityIdentifier else { return }
      say(.pressHeaderButton(id: id))
    }
    button = UIButton(configuration: .plain(), primaryAction: press)
    button.isPointerInteractionEnabled = true
    host.addSubview(button)
  }

  func come() {
    UIView.animate(withDuration: Metric.snapDuration) { [button] in
      button.configuration = Self.glass()
    }
  }

  func show(_ item: HeaderItem) {
    UIView.performWithoutAnimation {
      button.frame = item.frame.rect
      button.accessibilityIdentifier = item.id
      button.accessibilityLabel = item.label
      button.isEnabled = !item.states.contains(.disabled)
      button.accessibilityTraits = item.states.reduce(into: .button) { $0.insert($1.trait) }
      draw(item)
      button.layoutIfNeeded()
    }
  }

  func leave() {
    button.isUserInteractionEnabled = false
    UIView.animate(withDuration: Metric.snapDuration) { [button, images] in
      button.configuration = .plain()
      for image in images.values { image.alpha = 0 }
    } completion: { [button] _ in
      button.removeFromSuperview()
    }
  }

  private func draw(_ item: HeaderItem) {
    let names = Set(item.marks.map(\.symbol))
    for (name, image) in images where !names.contains(name) {
      image.removeFromSuperview()
      images[name] = nil
    }
    let emphasis = button.isEnabled ? 1 : Metric.dimEmphasis
    let tint = item.states.contains(.selected) ? button.window?.tintColor : nil
    for mark in item.marks {
      let drawn = image(mark.symbol)
      drawn.center = CGPoint(x: button.bounds.midX, y: button.bounds.midY)
      drawn.alpha = mark.share * emphasis
      drawn.tintColor = tint
    }
  }

  private func image(_ name: String) -> UIImageView {
    if let kept = images[name] { return kept }
    let drawn = UIImageView(image: symbols.image(.named(name), side: SymbolSize.large))
    button.addSubview(drawn)
    images[name] = drawn
    return drawn
  }
}
