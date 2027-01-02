struct Palette: Decodable, Equatable {
  let surface: Tint
  let raised: Tint
  let text: Tint
  let quiet: Tint
  let accent: Tint
  let onAccent: Tint
  let danger: Tint
  let waiting: Tint
  let positive: Tint
  let link: Tint
}
