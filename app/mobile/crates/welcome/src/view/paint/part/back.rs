use gpui::{App, Div, Styled as _, Window, div, px};
use sheet::{ElementState, Face, Frame, GlassButton};
use ui::{IconName, ReadPart, Readable as _};

use crate::journey::pose::faded;
use crate::journey::step::Step;
use crate::layout::Layout;
use crate::view::View;
use crate::view::ending::Ending;

type Way = (&'static str, IconName);

const ID: &str = "back";
const BACK: Way = ("Back", IconName::CaretLeft);
const CANCEL: Way = ("Cancel", IconName::X);
const SPOT: &str = "welcome";
const SIDE: f32 = 44.0;
const ON_PHONE: (f32, f32) = (14.0, 60.0);
const ON_PAD: (f32, f32) = (32.0, 40.0);
const LAST_TO_COME: (f32, f32) = (2.0, -1.0);

impl View {
    #[must_use]
    pub fn buttons(
        &self,
        window: &Window,
        cx: &App,
    ) -> Vec<GlassButton> {
        if self.ending == Ending::Over {
            return Vec::new();
        }
        let now = cx.background_executor().now();
        let pose = self.journey.pose(now);
        let walked = pose.page.min(1.0);
        let crossed = (1.0 - walked) * f32::from(u8::from(self.can_cancel()));
        let shown = (1.0 - pose.share_of(&[Step::Spaces])) * faded(pose.open, LAST_TO_COME);
        let frame = place(self.layout(window, now, cx));
        let state = (!self.can_go_back()).then_some(ElementState::Disabled);
        let button = |((label, icon), share): (Way, f32)| GlassButton {
            spot: SPOT.to_owned(),
            frame,
            face: Face::new((ID, label), icon)
                .in_state(state)
                .seen_by(share * shown),
        };
        [(CANCEL, crossed), (BACK, walked)].map(button).to_vec()
    }

    pub(in crate::view) fn room_of_the_button(
        &self,
        layout: Layout,
    ) -> Option<Div> {
        if !self.can_go_back() {
            return None;
        }
        let at_start = self.journey.is_at_start().then_some(CANCEL);
        let (label, _) = at_start.unwrap_or(BACK);
        let frame = place(layout);
        let room = div()
            .absolute()
            .left(px(frame.x))
            .top(px(frame.y))
            .w(px(frame.width))
            .h(px(frame.height))
            .readable(ReadPart::button(ID, label));
        Some(room)
    }
}

fn place(layout: Layout) -> Frame {
    let on_phone = layout.is_phone().then_some(ON_PHONE);
    let (x, y) = on_phone.unwrap_or(ON_PAD);
    Frame::square((layout.left + x, y), SIDE)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::Phase;

    use super::*;
    use crate::parts::start::Start;
    use crate::view::test_support::opened::{Device, Opened, PHONE, UPRIGHT, WIDE};

    const FROM: Frame = Frame {
        x: 31.0,
        y: 700.0,
        width: 26.0,
        height: 26.0,
    };

    #[gpui::test]
    fn it_is_where_the_thumb_finds_it_on_each_device(cx: &mut TestAppContext) {
        type Corner = (f32, f32);
        const CASES: [(Device, Corner); 3] = [
            (PHONE, (14.0, 60.0)),
            (WIDE, (32.0, 40.0)),
            (UPRIGHT, (32.0, 40.0)),
        ];
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        for (device, wanted) in CASES {
            opened.resize(device);
            let room = opened.frame_of("back");
            assert_eq!((room.x, room.y), wanted, "{device:?}");
            assert!(opened.glass().iter().all(|button| button.frame == room));
        }
    }

    fn shares(opened: &mut Opened<'_>) -> Vec<(String, f32)> {
        let glass = opened.glass().into_iter();
        glass
            .map(|button| (button.face.label.clone(), button.face.share()))
            .collect()
    }

    #[gpui::test]
    fn the_cross_of_adding_turns_into_the_way_back(cx: &mut TestAppContext) {
        type Case = (Start, Step, [f32; 2]);
        let add = || Start::Add { from: FROM };
        let cases: [Case; 4] = [
            (add(), Step::Scan, [1.0, 0.0]),
            (add(), Step::Address, [0.0, 1.0]),
            (Start::First, Step::Welcome, [0.0, 0.0]),
            (Start::First, Step::Scan, [0.0, 1.0]),
        ];
        for (start, step, [cross, caret]) in cases {
            let mut opened = Opened::with(start, cx);
            opened.settle();
            opened.go_on_to(step);
            let want = [("Cancel".to_owned(), cross), ("Back".to_owned(), caret)];
            assert_eq!(shares(&mut opened), want, "{step:?}");
        }
    }

    #[gpui::test]
    fn it_follows_the_finger_between_two_pages(cx: &mut TestAppContext) {
        let mut opened = Opened::with(Start::Add { from: FROM }, cx);
        opened.settle();
        opened.go_on_to(Step::Address);
        opened.hold(Phase::Moved, 120.0);
        let shares = shares(&mut opened);
        let whole: f32 = shares.iter().map(|(_, share)| share).sum();
        assert!((whole - 1.0).abs() < 0.01, "{shares:?}");
        assert!(shares.iter().all(|(_, share)| *share > 0.1), "{shares:?}");
    }

    #[gpui::test]
    fn there_is_no_way_back_from_the_spaces(cx: &mut TestAppContext) {
        let mut opened = Opened::connected(&["Home"], cx);
        opened.settle();
        assert!(shares(&mut opened).iter().all(|(_, share)| *share <= 0.0));
        assert!(!opened.shows("back"));
    }

    #[gpui::test]
    fn it_takes_no_press_while_everything_leaves(cx: &mut TestAppContext) {
        let mut opened = Opened::with(Start::Add { from: FROM }, cx);
        opened.settle();
        opened.press("back");
        let is_off = |button: &GlassButton| button.face.states == [ElementState::Disabled];
        assert!(opened.glass().iter().all(is_off));
        opened.settle();
        assert_eq!(opened.glass(), []);
    }
}
