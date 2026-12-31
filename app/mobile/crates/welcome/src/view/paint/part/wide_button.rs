use gpui::{
    Div, InteractiveElement as _, ParentElement as _, Stateful, StatefulInteractiveElement as _,
    Styled as _, div, px,
};
use ui::FlickerSpinner;

use crate::view::paint::look::Look;
use crate::view::paint::part::weight::Weight;

pub(crate) const GAP: f32 = 10.0;
const HEIGHT: f32 = 54.0;
const TEXT: f32 = 17.0;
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
            .h(px(HEIGHT))
            .w_full()
            .rounded(px(HEIGHT / 2.0))
            .bg(ground)
            .text_color(ink)
            .text_size(px(TEXT));
        match self.weight {
            Weight::Waiting => {
                let spinner = FlickerSpinner::new(self.id).size(px(SPINNER));
                button.child(spinner.color(ink))
            },
            Weight::Off => button.child(self.label),
            Weight::Main | Weight::Quiet => {
                let label = div().truncate().child(self.label);
                button.child(label).active(|style| style.opacity(PRESSED))
            },
        }
    }
}

pub(crate) fn beside(buttons: impl IntoIterator<Item = Stateful<Div>>) -> Div {
    let part = |button| div().flex_1().min_w_0().child(button);
    let parts = buttons.into_iter().map(part);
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
