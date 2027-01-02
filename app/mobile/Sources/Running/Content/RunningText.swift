struct RunningText: Decodable, Equatable {
  private static let usualName = 17.0
  private static let usualMonoName = 15.5
  private static let usualNameLine = 22.0
  private static let usualDetail = 13.5
  private static let usualMonoDetail = 12.0
  private static let usualDetailLine = 18.0
  private static let usualSpinner = 17.0
  private static let usualGap = 12.0
  private static let usualPartsGap = 5.0

  static let usual = RunningText()

  var scale = 1.0
  var huge = false
  var name = Self.usualName
  var monoName = Self.usualMonoName
  var nameLine = Self.usualNameLine
  var detail = Self.usualDetail
  var monoDetail = Self.usualMonoDetail
  var detailLine = Self.usualDetailLine
  var spinner = Self.usualSpinner
  var gap = Self.usualGap
  var partsGap = Self.usualPartsGap
}
