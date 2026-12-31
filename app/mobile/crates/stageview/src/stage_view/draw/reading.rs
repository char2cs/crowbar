use gpui::{App, Pixels, Point, SharedString, Window};
use stage::{Page, Scene};
use ui::ReadPart;

use crate::stage_view::StageView;
use crate::stage_view::draw::SHUT_STRIP;

type Turn = (f32, f32, f32);

impl StageView {
    #[must_use]
    pub fn reading(
        &self,
        parts: Vec<ReadPart>,
        window: &Window,
        cx: &App,
    ) -> Vec<ReadPart> {
        if self.is_covered() {
            return in_turn(parts, |_| 0.0);
        }
        let scene = self.scene(window, cx);
        let glass = self.header_buttons(window, cx).into_iter();
        let glass: Vec<SharedString> = glass.map(|button| button.face.id.into()).collect();
        let is_read =
            |part: &ReadPart| glass.contains(&part.id) || self.is_within_reach(part, &scene);
        let parts = parts.into_iter().filter(is_read).collect();
        in_turn(parts, |at| left_of_the_column(at, &scene))
    }

    fn is_within_reach(
        &self,
        part: &ReadPart,
        scene: &Scene,
    ) -> bool {
        let at = part.frame.center();
        if self.stage().shows_strip() {
            return f32::from(at.x) < scene.push || part.id == SHUT_STRIP;
        }
        page_at(at, scene).is_none_or(|page| !self.is_open_beneath(page))
    }
}

fn in_turn(
    mut parts: Vec<ReadPart>,
    column: impl Fn(Point<Pixels>) -> f32,
) -> Vec<ReadPart> {
    let turn = |part: &ReadPart| -> Turn {
        let at = part.frame.center();
        let row = f32::from(at.y).round();
        (column(at), row, part.frame.left().into())
    };
    parts.sort_by(|one, other| {
        let (one, other) = (turn(one), turn(other));
        let by_column = one.0.total_cmp(&other.0);
        let by_row = by_column.then(one.1.total_cmp(&other.1));
        by_row.then(one.2.total_cmp(&other.2))
    });
    parts
}

fn page_at(
    at: Point<Pixels>,
    scene: &Scene,
) -> Option<Page> {
    let x = f32::from(at.x);
    let on_it = scene
        .visible()
        .filter(|page| page.x <= x && x < page.x + page.width);
    on_it
        .last()
        .filter(|_| x >= scene.push)
        .map(|page| page.page)
}

fn left_of_the_column(
    at: Point<Pixels>,
    scene: &Scene,
) -> f32 {
    let page = page_at(at, scene);
    let place = scene.visible().find(|place| Some(place.page) == page);
    place.map_or(f32::NEG_INFINITY, |place| place.x)
}

#[cfg(test)]
mod tests {
    use gpui::{Bounds, TestAppContext, point, px, size};

    use super::*;
    use crate::test_support::opened::{Opened, open};

    type Placed = (&'static str, f32, f32, f32);

    const BUTTON: f32 = 44.0;

    fn part((id, x, y, height): Placed) -> ReadPart {
        let frame = Bounds::new(point(px(x), px(y)), size(px(BUTTON), px(height)));
        ReadPart::button(id, id).at(frame)
    }

    fn read(
        opened: &mut Opened,
        parts: &[Placed],
    ) -> String {
        let parts = parts.iter().copied().map(part).collect();
        let view = opened.view.clone();
        let read = opened
            .window
            .update(|window, cx| view.read(cx).reading(parts, window, cx));
        let read: Vec<_> = read.iter().map(|part| &*part.id).collect();
        read.join(" ")
    }

    #[gpui::test]
    fn a_column_is_read_row_by_row_before_the_next_one(cx: &mut TestAppContext) {
        let parts = [
            ("other", 700.0, 60.0, 56.0),
            ("row", 20.0, 200.0, 44.0),
            ("title", 70.0, 60.0, 55.6),
            ("back", 12.0, 66.0, 44.0),
        ];
        let mut opened = open(cx, (Page::Thread, px(1210.0)));
        assert_eq!(read(&mut opened, &parts), "back title row other");
        opened.settle(|view, window, cx| view.open_strip(window, cx));
        let within = ("host", 8.0, 300.0, 44.0);
        let parts = [parts[1], parts[0], within];
        assert_eq!(read(&mut opened, &parts), "row host", "the hosts alone");
    }
}
