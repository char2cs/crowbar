use gpui::{
    AnyElement, Div, FontWeight, IntoElement as _, ParentElement, Stateful, Styled as _, div, px,
};
use ui::{FlickerSpinner, PartRole, PartState, ReadPart, Readable as _};

use crate::layout::block::Place;
use crate::layout::foot::Foot;
use crate::view::paint::easel::Easel;
use crate::view::paint::look::Look;
use crate::view::paint::part::scene::Scene;
use crate::view::paint::part::wide_button::WideButton;
use crate::view::paint::part::words::{note, titled};

const TITLE_GAP: f32 = 8.0;
const FOOT_GAP: f32 = 10.0;
const SPINNER: f32 = 18.0;
const SPINNER_GAP: f32 = 11.0;

#[derive(Clone, Copy)]
pub(crate) struct Drawing<'a> {
    pub(crate) scene: Scene,
    pub(crate) easel: &'a Easel,
    pub(crate) look: &'a Look,
}

impl Drawing<'_> {
    pub(crate) fn noted<E: ParentElement>(
        &self,
        drawn: E,
        told: ReadPart,
    ) -> E {
        if !self.scene.is_current {
            return drawn;
        }
        drawn.readable(told)
    }

    fn placed(
        &self,
        (left, width): (f32, f32),
        order: f32,
    ) -> Div {
        div()
            .absolute()
            .left(px(left + self.scene.away(order)))
            .w(px(width))
            .opacity(self.scene.shown())
    }

    pub(crate) fn at(
        &self,
        (left, top, width): Place,
        order: f32,
    ) -> Div {
        self.placed((left, width), order).top(px(top))
    }

    pub(crate) fn foot(
        &self,
        order: f32,
        buttons: impl IntoIterator<Item = Stateful<Div>>,
    ) -> AnyElement {
        let row = match self.easel.layout.foot(self.scene.step) {
            Foot::FromTop(place) => self.at(place, order),
            Foot::FromBottom((left, _, width), above) => {
                self.placed((left, width), order).bottom(px(above))
            },
        };
        row.flex()
            .flex_col()
            .gap(px(FOOT_GAP))
            .children(buttons)
            .into_any_element()
    }

    pub(crate) fn heading(
        &self,
        text: &str,
    ) -> Div {
        let told = ReadPart::new("title", text.to_owned(), PartRole::Heading);
        self.noted(
            titled(text, self.easel.letters(self.scene.step), self.look),
            told,
        )
    }

    pub(crate) fn title(
        &self,
        text: &str,
        place: Place,
    ) -> AnyElement {
        let whole = self.at(place, 0.0);
        whole.child(self.heading(text)).into_any_element()
    }

    pub(crate) fn titled(
        &self,
        heading: Div,
        words: Div,
        place: Place,
    ) -> AnyElement {
        let later = self.scene.away(1.0) - self.scene.away(0.0);
        let words = div()
            .relative()
            .mt(px(TITLE_GAP))
            .left(px(later))
            .child(words);
        let texts = self.at(place, 0.0).child(heading).child(words);
        texts.into_any_element()
    }

    pub(crate) fn words(
        &self,
        text: &str,
    ) -> Div {
        self.noted_words(note(text.to_owned(), self.look.quiet), text)
    }

    pub(crate) fn warning(
        &self,
        text: &str,
    ) -> Div {
        let color = self.look.palette.destructive();
        self.noted_words(note(text.to_owned(), color), text)
    }

    pub(crate) fn noted_words(
        &self,
        drawn: Div,
        text: &str,
    ) -> Div {
        self.noted(
            drawn,
            ReadPart::new("note", text.to_owned(), PartRole::Text),
        )
    }

    pub(crate) fn waiting(
        &self,
        text: &'static str,
    ) -> Div {
        let spinner = FlickerSpinner::new("waiting");
        let spinner = spinner.size(px(SPINNER)).color(self.look.bright);
        let row = div()
            .flex()
            .items_center()
            .gap(px(SPINNER_GAP))
            .child(spinner)
            .child(text);
        self.noted_words(note(row, self.look.quiet), text)
    }

    pub(crate) fn button(
        &self,
        button: WideButton,
    ) -> Stateful<Div> {
        let told = ReadPart::button(button.id, button.label.clone());
        let takes_presses = button.weight.takes_presses();
        let drawn = button.drawn(self.look).font_weight(FontWeight::SEMIBOLD);
        if takes_presses {
            return self.noted(drawn, told);
        }
        self.noted(drawn, told.in_state(Some(PartState::Disabled)))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::journey::step::Step;
    use crate::view::View;
    use crate::view::test_support::opened::Opened;

    #[gpui::test]
    fn a_page_that_leaves_is_not_told_any_more(cx: &mut TestAppContext) {
        let mut opened = Opened::first(cx);
        opened.stand_at(Step::Address);
        opened.view.update(opened.cx, View::go_back);
        opened.pass(std::time::Duration::from_millis(20));
        assert!(!opened.shows("address"), "it is still seen, but gone");
        assert!(opened.shows("title"), "the one that comes is told at once");
    }
}
