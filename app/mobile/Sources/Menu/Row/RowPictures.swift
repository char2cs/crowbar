import UIKit

@MainActor
final class RowPictures {
  private var last: RowPicture?

  func draw(
    _ row: HeldRow,
    in host: UIView
  ) {
    last = RowPicture(of: row, in: host)
  }

  func picture(
    of row: HeldRow,
    in host: UIView
  ) -> RowPicture? {
    if let last, last.row == row { return last }
    draw(row, in: host)
    return last
  }
}
