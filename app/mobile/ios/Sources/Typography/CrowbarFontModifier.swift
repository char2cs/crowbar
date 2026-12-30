import SwiftUI
import UIKit

struct CrowbarFontModifier: ViewModifier {
  private static let sizes: [Font.TextStyle: CGFloat] = [
    .title3: Metric.title3Size,
    .headline: Metric.bodySize,
    .body: Metric.bodySize,
    .callout: Metric.calloutSize,
    .subheadline: Metric.subheadlineSize,
    .footnote: Metric.footnoteSize,
    .caption: Metric.captionSize,
  ]

  @ScaledMetric private var size: CGFloat
  @Environment(\.legibilityWeight) private var legibility
  private let weight: UIFont.Weight

  init(
    style: Font.TextStyle,
    weight: UIFont.Weight
  ) {
    let size = Self.sizes[style, default: Metric.bodySize]
    _size = ScaledMetric(wrappedValue: size, relativeTo: style)
    self.weight = weight
  }

  func body(content: Content) -> some View {
    content.font(Font(CrowbarFont.uiFont(size: size, weight: shown)))
  }

  private var shown: UIFont.Weight {
    legibility == .bold ? max(weight, .semibold) : weight
  }
}
