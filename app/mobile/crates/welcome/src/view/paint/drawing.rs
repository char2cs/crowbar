use gpui::{
    AnyElement, Div, FontWeight, IntoElement, ParentElement, Stateful, Styled as _, div, font, px,
};
use ui::{FlickerSpinner, PartRole, PartState, ReadPart, Readable as _};

use crate::layout::block::Place;
use crate::layout::foot::Foot;
use crate::view::paint::easel::Easel;
use crate::view::paint::look::Look;
use crate::view::paint::part::scene::Scene;
use crate::view::paint::part::wide_button::WideButton;
use crate::view::paint::part::words::{note, titled};

pub(crate) type Piece = (Place, f32, Div);

const TITLE_GAP: f32 = 8.0;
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
        let (away, shown) = self.scene.turned(order);
        let place = div().absolute().left(px(left + away));
        place.w(px(width)).opacity(shown)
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
        buttons: Div,
    ) -> AnyElement {
        let row = match self.easel.layout.foot(self.scene.step) {
            Foot::FromTop(place) => self.at(place, order),
            Foot::FromBottom((left, _, width), above) => {
                self.placed((left, width), order).bottom(px(above))
            },
        };
        row.child(buttons).into_any_element()
    }

    pub(crate) fn heading(
        &self,
        text: &str,
        room: f32,
    ) -> Div {
        let told = ReadPart::new("title", text.to_owned(), PartRole::Heading);
        let letters = Easel::letters(self.easel.layout, self.scene.step);
        let letters = (&font(self.look.heading), letters);
        let words = text.split_whitespace();
        let letters = self.easel.fitting.fitted(words, letters, room);
        self.noted(titled(text, letters, self.look), told)
    }

    pub(crate) fn title(
        &self,
        text: &str,
        place: Place,
    ) -> Piece {
        let (_, _, width) = place;
        (place, 0.0, self.heading(text, width))
    }

    pub(crate) fn titled(
        &self,
        title: &str,
        words: Div,
        place: Place,
    ) -> Piece {
        let (_, _, width) = place;
        let later = self.scene.away(1.0) - self.scene.away(0.0);
        let words = div()
            .relative()
            .mt(px(TITLE_GAP))
            .left(px(later))
            .child(words);
        let heading = self.heading(title, width);
        (place, 0.0, div().child(heading).child(words))
    }

    pub(crate) fn words(
        &self,
        text: &str,
    ) -> Div {
        self.noted_words(note(text.to_owned(), self.look.quiet, self.look), text)
    }

    pub(crate) fn warning(
        &self,
        text: &str,
    ) -> Div {
        let color = self.look.palette.destructive();
        self.noted_words(note(text.to_owned(), color, self.look), text)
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
        let spinner = spinner
            .size(px(SPINNER * self.look.scale))
            .color(self.look.bright);
        let row = div()
            .flex()
            .flex_wrap()
            .items_center()
            .gap(px(SPINNER_GAP))
            .child(spinner)
            .child(text);
        self.noted_words(note(row, self.look.quiet, self.look), text)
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
