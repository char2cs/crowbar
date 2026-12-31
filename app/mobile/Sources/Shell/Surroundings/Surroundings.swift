import UIKit

struct Surroundings: Encodable, Equatable {
  private static let textSize: CGFloat = 17

  let safeArea: Insets
  let dark: Bool
  let textScale: Double
  let traits: [DeviceTrait]

  @MainActor
  init(around view: UIView) {
    let traits = view.traitCollection
    safeArea = Insets(view.safeAreaInsets)
    dark = traits.userInterfaceStyle == .dark
    textScale =
      UIFontMetrics(forTextStyle: .body)
      .scaledValue(for: Self.textSize, compatibleWith: traits) / Self.textSize
    self.traits = DeviceTrait.allCases.filter { $0.isOn(traits) }
  }
}
