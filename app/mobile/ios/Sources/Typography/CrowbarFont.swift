import UIKit

enum CrowbarFont {
  static let heading = "InstrumentSerif-Regular"
  static let plain = "CalSansUI-Regular"

  private static let weights: [(least: UIFont.Weight, name: String)] = [
    (.bold, "CalSansUI-Bold"),
    (.semibold, "CalSansUI-SemiBold"),
    (.medium, "CalSansUI-Medium"),
  ]

  static func uiFont(
    size: CGFloat,
    weight: UIFont.Weight
  ) -> UIFont {
    let name = weights.first { $0.least <= weight }?.name ?? plain
    return UIFont(name: name, size: size) ?? .systemFont(ofSize: size, weight: weight)
  }

  static func headingFont(size: CGFloat) -> UIFont {
    UIFont(name: heading, size: size) ?? .systemFont(ofSize: size)
  }
}
