import UIKit

enum Scheme: String, Codable, CaseIterable, Identifiable {
  case light, dark, auto

  var id: Self { self }

  var style: UIUserInterfaceStyle {
    switch self {
    case .light: .light
    case .dark: .dark
    case .auto: .unspecified
    }
  }

  var icon: Symbol {
    switch self {
    case .light: .named("Sun")
    case .dark: .named("Moon")
    case .auto: .named("CircleHalf")
    }
  }

  var title: String {
    switch self {
    case .light: "Light"
    case .dark: "Dark"
    case .auto: "System"
    }
  }
}
