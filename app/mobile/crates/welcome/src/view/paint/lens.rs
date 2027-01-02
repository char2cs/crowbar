mod camera_marks;
mod face;

use gpui::{
    AnyElement, Context, InteractiveElement as _, IntoElement as _, ParentElement as _,
    StatefulInteractiveElement as _, Styled as _, div, px,
};
use sheet::Frame;
use ui::{PartRole, ReadPart, Readable as _};

use crate::journey::pose::Pose;
use crate::journey::step::Step;
use crate::layout::Layout;
use crate::layout::lens_place::{LensPlace, square_within};
use crate::view::View;
use crate::view::ending::Ending;
use crate::view::paint::easel::Easel;
use crate::view::paint::look::Look;

const IN_THE_STRIP: (f32, f32) = (26.0, 8.0);
pub(in crate::view) const CONNECT: &str = "Connect your computer";

fn landed(slot: Frame) -> LensPlace {
    let (side, corner) = IN_THE_STRIP;
    LensPlace {
        frame: square_within(slot, side),
        corner,
    }
}

impl View {
    pub(in crate::view) fn lens_place(
        &self,
        layout: Layout,
        pose: &Pose,
    ) -> LensPlace {
        let (before, after) = (layout.lens(pose.before), layout.lens(pose.after));
        let here = before.toward(after, pose.passed());
        let there = self.slot.map_or(here, landed);
        let origin = self.parts.start.origin().map(LensPlace::round);
        let origin = origin.unwrap_or_else(|| layout.lens(Step::Scan));
        here.toward(there, pose.land)
            .toward(origin, 1.0 - pose.open)
    }

    fn lens_told(&self) -> Option<ReadPart> {
        let button = |id: &'static str, label: &'static str| Some(ReadPart::button(id, label));
        if self.ending != Ending::Open {
            return None;
        }
        match self.journey.step() {
            Step::Welcome => button("connect", CONNECT),
            Step::Scan => {
                let told = self.camera_words().unwrap_or("Camera");
                Some(ReadPart::new("camera", told, PartRole::Image))
            },
            Step::Address | Step::Print | Step::Code => button("scan", "Scan the code instead"),
            Step::Spaces => None,
        }
    }

    pub(in crate::view) fn lens(
        &self,
        easel: &Easel,
        look: &Look,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let pose = &easel.pose;
        let place = self.lens_place(easel.layout, pose);
        let frame = place.frame;
        let fades = pose.land * f32::from(u8::from(self.slot.is_none()));
        let lens = div()
            .id("lens")
            .absolute()
            .left(px(frame.x))
            .top(px(frame.y))
            .w(px(frame.width))
            .h(px(frame.height))
            .rounded(px(place.rounded()))
            .overflow_hidden()
            .opacity(1.0 - fades)
            .children(self.faces(easel, look, &place));
        let Some(told) = self.lens_told() else {
            return lens.into_any_element();
        };
        let is_button = told.role == PartRole::Button;
        let lens = lens.readable(told);
        if !is_button {
            return lens.into_any_element();
        }
        lens.on_click(cx.listener(|view, _, _, cx| view.scan(cx)))
            .into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Edges, TestAppContext};

    use super::*;
    use crate::journey::Journey;
    use crate::parts::start::Start;
    use crate::view::test_support::opened::{Opened, PHONE};

    const PLUS: Frame = Frame {
        x: 31.0,
        y: 700.0,
        width: 26.0,
        height: 26.0,
    };

    #[gpui::test]
    fn it_grows_out_of_the_plus_and_flies_to_its_place(cx: &mut TestAppContext) {
        const SLOT: Frame = Frame {
            x: 22.0,
            y: 300.0,
            width: 44.0,
            height: 44.0,
        };
        let opened = Opened::with(Start::Add { from: PLUS }, cx);
        opened
            .view
            .update(opened.cx, |view, _| view.slot = Some(SLOT));
        let room = gpui::size(px(PHONE.0), px(PHONE.1));
        let layout = Layout::of((room, Edges::default()), 0.0);
        let cases = [
            (Step::Scan, (0.0, 0.0), (31.0, 700.0, 26.0)),
            (Step::Scan, (1.0, 0.0), (16.0, 116.0, 370.0)),
            (Step::Spaces, (1.0, 0.0), (28.0, 118.0, 54.0)),
            (Step::Spaces, (1.0, 1.0), (31.0, 309.0, 26.0)),
        ];
        for (step, (open, land), wanted) in cases {
            let mut pose = Journey::begin(step, open).pose(std::time::Instant::now());
            pose.land = land;
            let place = |view: &View, _: &gpui::App| view.lens_place(layout, &pose);
            let frame = opened.view.read_with(opened.cx, place).frame;
            assert_eq!((frame.x, frame.y, frame.width), wanted, "{step:?} {open}");
        }
    }
}
