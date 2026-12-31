import Foundation

enum Symbol: Decodable, Equatable {
  case named(String)
  case picture(Data)

  private struct Name: Decodable {
    let name: String
  }

  private struct Picture: Decodable {
    let data: Data
  }

  static let variants = Variants<Self>([
    "symbol": Variants.each(Name.self) { .named($0.name) },
    "picture": Variants.each(Picture.self) { .picture($0.data) },
  ])

  static func own(_ symbol: OwnSymbol) -> Self { .named(symbol.rawValue) }

  init(from decoder: any Decoder) throws {
    self = try Self.variants.read(decoder)
  }
}
