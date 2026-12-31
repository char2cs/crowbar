use gpui::{
    Div, Font, InteractiveElement as _, IntoElement, ParentElement as _, SharedString, Stateful,
    StatefulInteractiveElement as _, Styled as _, div, px,
};
use ui::FlickerSpinner;

use crate::journey::stop_of;
use crate::view::paint::look::Look;
use crate::view::paint::part::fitting::Fitting;
use crate::view::paint::part::weight::Weight;

const GAP: f32 = 10.0;
const HEIGHT: f32 = 54.0;
pub(crate) const TEXT: f32 = 17.0;
pub(crate) const LINE: f32 = 22.0;
pub(crate) const PADDING: (f32, f32) = (16.0, 14.0);
const SPINNER: f32 = 18.0;
const PRESSED: f32 = 0.8;

#[derive(Debug, Clone)]
pub(crate) struct WideButton {
    pub(crate) id: &'static str,
    pub(crate) label: String,
    pub(crate) weight: Weight,
}

impl WideButton {
    pub(crate) fn new(
        id: &'static str,
        label: impl Into<String>,
        weight: Weight,
    ) -> Self {
        Self {
            id,
            label: label.into(),
            weight,
        }
    }

    pub(crate) fn drawn(
        self,
        look: &Look,
    ) -> Stateful<Div> {
        let (ground, ink) = match self.weight {
            Weight::Main | Weight::Waiting => (look.accent, look.on_accent),
            Weight::Quiet => (look.softer(), look.ink),
            Weight::Off => (look.softer(), look.quiet),
        };
        let button = div()
            .id(self.id)
            .relative()
            .flex()
            .items_center()
            .justify_center()
            .min_h(px(HEIGHT))
            .w_full()
            .rounded(px(HEIGHT / 2.0))
            .bg(ground)
            .text_color(ink)
            .text_size(px(TEXT * look.scale));
        match self.weight {
            Weight::Waiting => {
                let spinner = FlickerSpinner::new(self.id).size(px(SPINNER * look.scale));
                button.child(spinner.color(ink))
            },
            Weight::Off => button.child(worded(self.label, look)),
            Weight::Main | Weight::Quiet => {
                let label = worded(self.label, look);
                button.child(label).active(|style| style.opacity(PRESSED))
            },
        }
    }
}

pub(crate) fn below(buttons: impl IntoIterator<Item = impl IntoElement>) -> Div {
    div().flex().flex_col().gap(px(GAP)).children(buttons)
}

pub(crate) fn growth(
    label: &str,
    font: &Font,
    room: f32,
    fitting: &Fitting,
) -> f32 {
    if fitting.scale <= 1.0 {
        return 0.0;
    }
    let (along, down) = PADDING;
    let size = TEXT * fitting.scale;
    let lines = fitting.lines(label, (font, size), 2.0f32.mul_add(-along, room));
    let text = stop_of(lines) * LINE * fitting.scale;
    (2.0f32.mul_add(down, text) - HEIGHT).max(0.0)
}

pub(crate) fn worded(
    label: impl Into<SharedString>,
    look: &Look,
) -> Div {
    let label = div().child(label.into());
    if !look.is_grown() {
        return label.truncate();
    }
    let (along, down) = PADDING;
    let label = label.px(px(along)).py(px(down)).min_w_0().text_center();
    label.line_height(px(LINE * look.scale))
}

pub(crate) fn beside(
    buttons: impl IntoIterator<Item = Stateful<Div>>,
    look: &Look,
) -> Div {
    let buttons = buttons.into_iter();
    if look.is_large() {
        return below(buttons);
    }
    let parts = buttons.map(|button| div().flex_1().min_w_0().child(button));
    div().flex().gap(px(GAP)).children(parts)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::journey::step::Step;
    use crate::view::test_support::opened::Opened;

    #[gpui::test]
    fn it_is_as_high_whatever_is_in_it(cx: &mut TestAppContext) {
        const CASES: [(&str, bool); 3] = [("", false), ("s", true), ("\n", false)];
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        for (typed, takes_presses) in CASES {
            opened.write(typed);
            let height = opened.frame_of("continue").height;
            assert!((height - HEIGHT).abs() < f32::EPSILON, "{typed}: {height}");
            assert_eq!(opened.is_enabled("continue"), takes_presses, "{typed}");
        }
    }
}
