struct ThemeContent: Decodable, Equatable {
  let title: String
  let scheme: Scheme
  let colors: ThemeColors?
}
