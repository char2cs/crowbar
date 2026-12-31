use gpui::{
    AnyElement, Context, Div, IntoElement as _, ParentElement as _,
    StatefulInteractiveElement as _, Styled as _, px,
};

use crate::journey::stop_of;
use crate::parts::space::Space;
use crate::view::View;
use crate::view::act::spaces::way;
use crate::view::paint::drawing::Drawing;
use crate::view::paint::look::Look;
use crate::view::paint::page::place::{HEIGHT, place};
use crate::view::paint::part::weight::Weight;
use crate::view::paint::part::wide_button::WideButton;

const EMPTY: &str = "It has no spaces yet. Add one on the computer and it shows up here.";
const MANY: &str = "Swipe to the space you want to open.";
const ONE: &str = "It has one space.";
const FADES: f32 = 0.68;
const LAST: f32 = 3.0;

impl View {
    pub(super) fn spaces_page(
        &self,
        drawing: &Drawing<'_>,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        let Some(spaces) = self.arrived(cx) else {
            return self.without_spaces(drawing.waiting("Connecting"), drawing, cx);
        };
        let words = match spaces.len() {
            0 => return self.without_spaces(self.said(EMPTY, drawing), drawing, cx),
            1 => ONE,
            _ => MANY,
        };
        let look = Look::of(drawing.easel.theme, &self.theme_of(&spaces));
        let colored = Drawing {
            look: &look,
            ..*drawing
        };
        let words = self.said(words, &colored);
        let mut parts = self.connected_words(words, &colored);
        parts.push(self.places(&spaces, &colored, cx));
        parts.extend(self.open_button(&spaces, &colored, cx));
        parts
    }

    fn connected_words(
        &self,
        words: Div,
        drawing: &Drawing<'_>,
    ) -> Vec<AnyElement> {
        let connected = self.connected.as_ref();
        let name = connected.map_or("", |connected| &connected.name);
        let layout = drawing.easel.layout;
        let place = layout.at(|blocks| blocks.arrival);
        let heading = drawing.heading(&format!("{name} is connected"));
        vec![drawing.titled(heading, words, place)]
    }

    fn without_spaces(
        &self,
        words: Div,
        drawing: &Drawing<'_>,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        let another = WideButton::new("another", "Connect another computer", Weight::Quiet);
        let press = cx.listener(|view, _, _, cx| view.scan(cx));
        let another = drawing.button(another).on_click(press);
        let mut parts = self.connected_words(words, drawing);
        parts.push(drawing.foot(2.0, [another]));
        parts
    }

    fn open_button(
        &self,
        spaces: &[Space],
        drawing: &Drawing<'_>,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        let space = spaces.get(self.picked(spaces))?;
        let open = WideButton::new("open", format!("Open {}", space.name), Weight::Main);
        let press = cx.listener(|view, _, _, cx| view.land(cx));
        Some(drawing.foot(LAST, [drawing.button(open).on_click(press)]))
    }

    fn places(
        &self,
        spaces: &[Space],
        drawing: &Drawing<'_>,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let layout = drawing.easel.layout;
        let picked = self.picked.position(drawing.easel.now);
        let target = self.picked.target();
        let places = spaces.iter().enumerate().map(|(at, space)| {
            let stop = stop_of(at);
            let away = stop - picked;
            place(space, stop.total_cmp(&target), drawing)
                .left(px(away * way(layout)))
                .opacity(away.abs().min(1.0).mul_add(-FADES, 1.0))
                .on_click(cx.listener(move |view, _, _, cx| view.pick(at, cx)))
        });
        let places: Vec<_> = places.collect();
        let whole = drawing.at(layout.at(|blocks| blocks.places), 2.0);
        whole.h(px(HEIGHT)).children(places).into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::view::test_support::opened::{Opened, PHONE, UPRIGHT, WIDE};

    #[gpui::test]
    fn it_says_how_many_spaces_there_are(cx: &mut TestAppContext) {
        type Case = (&'static [&'static str], &'static str, &'static str);
        const CASES: [Case; 3] = [
            (
                &[],
                "It has no spaces yet. Add one on the computer and it shows up here.",
                "another",
            ),
            (&["Home"], "It has one space.", "open"),
            (
                &["Home", "Work"],
                "Swipe to the space you want to open.",
                "open",
            ),
        ];
        let mut opened = Opened::connected(&[], cx);
        for (names, wanted, way_on) in CASES {
            opened.shelf.has(names);
            opened.settle();
            assert_eq!(opened.label_of("title"), "Studio Mac is connected");
            assert_eq!(opened.label_of("note"), wanted);
            assert!(opened.shows(way_on), "{names:?}");
        }
    }

    #[gpui::test]
    fn the_spaces_stand_between_the_words_and_the_button(cx: &mut TestAppContext) {
        let mut opened = Opened::connected(&["Home", "Work"], cx);
        for device in [PHONE, WIDE, UPRIGHT] {
            opened.resize(device);
            let lowest = opened.one_under_the_other(&["title", "note", "space Home", "open"]);
            assert!(lowest < device.1, "{device:?}");
        }
    }
}
