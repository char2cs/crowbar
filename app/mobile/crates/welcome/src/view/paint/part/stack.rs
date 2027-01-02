use gpui::{
    AnyElement, Div, InteractiveElement as _, IntoElement as _, ParentElement as _, SharedString,
    Stateful, StatefulInteractiveElement as _, Styled as _, div, px,
};

use crate::journey::step::Step;
use crate::view::paint::drawing::{Drawing, Piece};

const BETWEEN: f32 = 20.0;
const AT_THE_END: f32 = 50.0;
const ABOVE_KEYBOARD: f32 = 12.0;

impl Drawing<'_> {
    pub(crate) fn laid(
        &self,
        pieces: Vec<Piece>,
        foot: Option<(f32, Div)>,
    ) -> Vec<AnyElement> {
        if self.look.is_grown() {
            return vec![self.stacked(pieces, foot)];
        }
        let placed = pieces.into_iter().map(|(place, order, drawn)| {
            let place = self.at(place, order);
            place.child(drawn).into_any_element()
        });
        let foot = foot.map(|(order, drawn)| self.foot(order, drawn));
        placed.chain(foot).collect()
    }

    fn stacked(
        &self,
        pieces: Vec<Piece>,
        foot: Option<(f32, Div)>,
    ) -> AnyElement {
        let (first, _) = self.easel.layout.room(self.scene.step);
        let tops = pieces.iter().map(|((_, top, _), ..)| *top);
        let above = tops.clone().next().map_or(0.0, |top| top - first);
        let slots = tops.clone().skip(1).zip(tops).map(|(next, top)| next - top);
        let slots: Vec<f32> = slots.chain([0.0]).collect();
        let rows = pieces.into_iter().zip(slots).map(|(piece, slot)| {
            let ((left, _, width), order, drawn) = piece;
            let row = self.row((left, width), order, drawn);
            row.min_h(px(slot)).pb(px(BETWEEN))
        });
        let foot = foot.map(|(order, drawn)| {
            let (left, _, width) = self.easel.layout.foot(self.scene.step).place();
            self.row((left, width), order, drawn).mt_auto()
        });
        self.column()
            .pt(px(above.max(0.0)))
            .children(rows)
            .children(foot)
            .into_any_element()
    }

    fn row(
        &self,
        (left, width): (f32, f32),
        order: f32,
        drawn: Div,
    ) -> Div {
        let (away, shown) = self.scene.turned(order);
        let drawn = div()
            .relative()
            .left(px(left + away))
            .w(px(width))
            .opacity(shown)
            .child(drawn);
        div().flex_none().child(drawn)
    }

    fn column(&self) -> Stateful<Div> {
        let step = self.scene.step;
        let layout = self.easel.layout;
        let (top, bottom) = layout.room(step);
        let end = (AT_THE_END - layout.keyboard).max(ABOVE_KEYBOARD);
        let column = div()
            .id(SharedString::from(format!("page {step:?}")))
            .absolute()
            .left_0()
            .right_0()
            .top(px(top))
            .bottom(px(bottom))
            .flex()
            .flex_col()
            .pb(px(end))
            .overflow_y_scroll();
        let is_typed = matches!(step, Step::Address | Step::Code);
        if is_typed && self.easel.pose.after == step {
            return column.track_scroll(&self.easel.typed);
        }
        column
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Edges, TestAppContext, px};
    use ui::{ReadPart, Theme};

    use crate::journey::step::Step;
    use crate::meeting::computer::Computer;
    use crate::meeting::introduction::Introduction;
    use crate::meeting::trouble::Trouble;
    use crate::view::test_support::opened::{DUO, Device, Opened, PHONE};

    type Screen = (Device, f32);

    const SCALES: [f32; 4] = [1.15, 1.5, 2.0, Theme::LARGEST_TEXT_SCALE];
    const DEVICES: [Screen; 2] = [(PHONE, 0.0), (DUO, 84.0)];
    const KEYBOARD: f32 = 336.0;
    const FAR: f32 = 5000.0;
    const PRINT: &str = "sha256:abab cdcd efef 0101 2323 4545 6767 8989";

    fn studio() -> Computer {
        let introduction = Introduction::Address {
            endpoint: "studio-mac.local:1".to_owned(),
            fingerprint: PRINT.to_owned(),
        };
        Computer::known_by(introduction)
    }

    fn meet(
        opened: &mut Opened<'_>,
        trouble: Option<Trouble>,
    ) {
        opened.change(|view, _| {
            view.meeting.computer = Some(studio());
            view.meeting.trouble = trouble;
        });
        opened.settle();
    }

    fn stand_on(
        opened: &mut Opened<'_>,
        (device, right): Screen,
    ) -> f32 {
        let safe = Edges {
            right: px(right),
            ..Edges::default()
        };
        opened.stand_on(device, safe);
        device.0 - right
    }

    fn apart(told: &[ReadPart]) {
        let count = told.len();
        let pairs = (0..count * count).map(|at| (at / count, at % count));
        for (one, two) in pairs.filter(|(one, two)| one < two) {
            let shared = told[one].frame.intersect(&told[two].frame).size;
            let is_apart = shared.width <= px(0.5) || shared.height <= px(0.5);
            assert!(is_apart, "{one} is over {two}: {told:#?}");
        }
    }

    fn reads_whole(
        opened: &mut Opened<'_>,
        screen: Screen,
        (keyboard, last): (f32, &str),
    ) {
        let (device, _) = screen;
        let right = stand_on(opened, screen);
        opened.raise_keyboard(keyboard);
        opened.scroll(-FAR);
        let told = opened.elements();
        apart(&told);
        for part in &told {
            let is_inside = part.frame.left() >= px(0.0) && part.frame.right() <= px(right);
            assert!(
                is_inside || part.id.contains("space "),
                "{device:?}: {part:#?}"
            );
        }
        opened.scroll(FAR);
        let end = opened.frame_of(last);
        let end = end.y + end.height;
        assert!(
            end <= device.1 - keyboard,
            "{device:?}: {last} ends at {end}"
        );
    }

    fn reads_whole_everywhere(
        opened: &mut Opened<'_>,
        (keyboard, last): (f32, &str),
    ) {
        let devices = SCALES.map(|scale| DEVICES.map(|device| (scale, device)));
        for (scale, device) in devices.concat() {
            opened.scale_text(scale);
            reads_whole(opened, device, (keyboard, last));
        }
    }

    #[gpui::test]
    fn the_camera_and_its_errors_are_read_whole(cx: &mut TestAppContext) {
        const CASES: [(Option<Trouble>, &str); 4] = [
            (None, "note"),
            (Some(Trouble::Silent), "type"),
            (Some(Trouble::NoLocalNetwork), "type"),
            (Some(Trouble::LinkSpent), "type"),
        ];
        let mut opened = Opened::first(cx);
        reads_whole_everywhere(&mut opened, (0.0, "connect"));
        opened.stand_at(Step::Scan);
        reads_whole_everywhere(&mut opened, (0.0, "type"));
        for (trouble, last) in CASES {
            meet(&mut opened, trouble);
            reads_whole_everywhere(&mut opened, (0.0, last));
        }
        opened.change(|view, _| view.filming.refuse());
        reads_whole_everywhere(&mut opened, (0.0, "type"));
    }

    #[gpui::test]
    fn what_is_typed_is_read_whole(cx: &mut TestAppContext) {
        const CASES: [(Step, f32, &str); 3] = [
            (Step::Address, KEYBOARD, "continue"),
            (Step::Print, 0.0, "differs"),
            (Step::Code, KEYBOARD, "note"),
        ];
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        for (step, keyboard, last) in CASES {
            opened.go_on_to(step);
            meet(&mut opened, None);
            reads_whole_everywhere(&mut opened, (keyboard, last));
        }
    }

    #[gpui::test]
    fn the_keyboard_leaves_the_field_in_sight(cx: &mut TestAppContext) {
        const CASES: [(Step, &str); 2] = [(Step::Address, "address"), (Step::Code, "code")];
        let mut opened = Opened::first(cx);
        opened.scale_text(Theme::LARGEST_TEXT_SCALE);
        opened.stand_at(Step::Address);
        let cases = DEVICES.map(|device| CASES.map(|case| (device, case)));
        for ((device, right), (step, field)) in cases.concat() {
            stand_on(&mut opened, (device, right));
            opened.go_on_to(step);
            opened.raise_keyboard(0.0);
            opened.raise_keyboard(KEYBOARD);
            let frame = opened.frame_of(field);
            let is_seen = frame.height > 170.0 && frame.y >= 108.0;
            let end = frame.y + frame.height;
            assert!(
                is_seen && end <= device.1 - KEYBOARD,
                "{device:?} {frame:?}"
            );
        }
    }

    #[gpui::test]
    fn the_spaces_are_read_whole(cx: &mut TestAppContext) {
        const CASES: [(&[&str], &str); 2] = [(&["Home", "Work"], "open"), (&[], "another")];
        let mut opened = Opened::connected(&["Home"], cx);
        for (names, last) in CASES {
            opened.shelf.has(names);
            opened.settle();
            reads_whole_everywhere(&mut opened, (0.0, last));
        }
    }
}
