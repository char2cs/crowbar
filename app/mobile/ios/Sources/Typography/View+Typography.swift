import SwiftUI
import UIKit

extension View {
  func crowbarHeading(
    size: CGFloat,
    relativeTo style: Font.TextStyle
  ) -> some View {
    modifier(CrowbarHeadingModifier(size: size, style: style))
  }

  func crowbarUI(
    _ style: Font.TextStyle = .body,
    weight: UIFont.Weight = .regular
  ) -> some View {
    modifier(CrowbarFontModifier(style: style, weight: weight))
  }
}
