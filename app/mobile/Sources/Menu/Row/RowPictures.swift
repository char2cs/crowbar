import UIKit

@MainActor
final class RowPictures {
  typealias Render = @MainActor (HeldRow, UIView) -> UIImage?

  private let render: Render
  private var last: RowPicture?

  init(render: @escaping Render = RowPicture.render) {
    self.render = render
  }

  @discardableResult
  func draw(
    _ row: HeldRow,
    in host: UIView
  ) -> RowPicture {
    let picture = RowPicture(row: row, image: render(row, host))
    last = picture
    return picture
  }

  func picture(
    of row: HeldRow,
    in host: UIView
  ) -> RowPicture {
    if let last, last.row == row { return last }
    return draw(row, in: host)
  }
}
