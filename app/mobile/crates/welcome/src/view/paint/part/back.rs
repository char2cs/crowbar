use gpui::{
    AnyElement, Context, InteractiveElement as _, IntoElement as _, ParentElement as _,
    StatefulInteractiveElement as _, Styled as _, div, px,
};
use sheet::ElementRole;
use ui::{Icon, IconName};

use crate::journey::pose::faded;
use crate::journey::step::Step;
use crate::view::View;
use crate::view::paint::easel::Easel;
use crate::view::paint::look::Look;
use crate::view::paint::part::sights::element;

const SIDE: f32 = 44.0;
const CARET: f32 = 20.0;
const CROSS: f32 = 18.0;
const ON_PHONE: (f32, f32) = (14.0, 60.0);
const ON_PAD: (f32, f32) = (32.0, 40.0);
const LAST_TO_COME: (f32, f32) = (2.0, -1.0);

impl View {
    pub(in crate::view) fn back_button(
        &self,
        easel: &Easel,
        look: &Look,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let pose = easel.pose;
        let walked = pose.page.min(1.0);
        let crossed = (1.0 - walked) * f32::from(u8::from(self.can_cancel()));
        let shown = walked.max(crossed.ceil());
        let shown = shown * (1.0 - pose.share_of(&[Step::Spaces]));
        let (left, top) = place(easel);
        let button = div()
            .id("back")
            .absolute()
            .left(px(left))
            .top(px(top))
            .size(px(SIDE))
            .rounded(px(SIDE / 2.0))
            .bg(look.soft())
            .opacity(shown * faded(pose.open, LAST_TO_COME))
            .child(glyph(IconName::CaretLeft, (CARET, 1.0 - crossed), look))
            .child(glyph(IconName::X, (CROSS, crossed), look));
        if !self.can_go_back() {
            return button.into_any_element();
        }
        let told = element("back", self.back_label(), ElementRole::Button);
        let button = easel.sights.note(button, told);
        button
            .on_click(cx.listener(|view, _, _, cx| view.go_back(cx)))
            .into_any_element()
    }

    fn back_label(&self) -> &'static str {
        if self.journey.is_at_start() {
            return "Cancel";
        }
        "Back"
    }
}

fn place(easel: &Easel) -> (f32, f32) {
    if easel.layout.is_phone() {
        return ON_PHONE;
    }
    ON_PAD
}

fn glyph(
    name: IconName,
    (size, share): (f32, f32),
    look: &Look,
) -> AnyElement {
    div()
        .absolute()
        .inset_0()
        .flex()
        .items_center()
        .justify_center()
        .opacity(share)
        .child(Icon::new(name).size(px(size)).color(look.ink))
        .into_any_element()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::journey::step::Step;
    use crate::view::test_support::opened::{Device, Opened, PHONE, UPRIGHT, WIDE};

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
            let frame = opened.frame_of("back");
            assert_eq!((frame.x, frame.y), wanted, "{device:?}");
        }
    }
}
