pub(crate) mod field;
mod growing;

use std::rc::Rc;

use gpui::{
    AnyElement, Context, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, Window, div, px,
};
use ui::{Extents, VirtualRows};

use crate::look::{Look, PLAIN_REM};
use crate::view::View;
use crate::view::draw::fade;
use crate::view::draw::fade::faded::Faded;
use crate::view::draw::fade::rows::rows_within;
use crate::view::draw::finder::field::height;
use crate::view::draw::rowset::hit::Hit;
use crate::view::draw::words;

const TOP: f32 = 4.0;
const SIDE: f32 = 12.0;
const STEP: f32 = 18.0;
const RECENT: f32 = 14.0;
const RECENT_LINE: f32 = 20.0;
const TAIL: f32 = 40.0;

impl View {
    pub(crate) fn finder(
        &self,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let shown = self.finder.slide.position(self.clock.now());
        if shown <= 0.0 {
            return None;
        }
        let finder = div()
            .absolute()
            .left(px(self.stand.insets.left))
            .right(px(self.stand.insets.right))
            .bottom_0()
            .top(px(self.stand.insets.top + TOP))
            .flex()
            .flex_col()
            .occlude()
            .opacity(shown.min(1.0))
            .child(self.search_field((look, shown.min(1.0)), cx))
            .children(self.search_note(look, cx))
            .child(self.hits(look, cx));
        Some(finder.into_any_element())
    }

    #[must_use]
    pub fn search_ends_at(
        &self,
        window: &Window,
    ) -> Option<f32> {
        let is_seen = self.finder.slide.position(self.clock.now()) > 0.0;
        let scale = f32::from(window.rem_size()) / PLAIN_REM;
        is_seen.then(|| self.stand.insets.top + TOP + height(scale))
    }

    fn found_extents(
        &self,
        hit: &Hit,
    ) -> Extents {
        if !hit.look.is_huge() {
            return self.finder.extents(hit.look.scale);
        }
        let heights = self.finder.found.iter().map(|found| hit.points(found));
        let ends = heights.scan(0.0, |end, height| {
            *end += height * hit.look.scale;
            Some(*end)
        });
        Extents::Stacked(std::iter::once(0.0).chain(ends).collect::<Vec<_>>().into())
    }

    fn search_note(
        &self,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let query = self.finder.field.read(cx).text().trim().to_owned();
        let text = match (query.is_empty(), self.finder.found.is_empty()) {
            (true, false) => "Recent".to_owned(),
            (false, true) => format!("No thread matches “{query}”."),
            _ => return None,
        };
        let note = div()
            .relative()
            .flex_none()
            .mx(px(STEP + 2.0))
            .mt(px(SIDE + 2.0))
            .text_size(Look::size(RECENT))
            .line_height(look.points(RECENT_LINE))
            .text_color(look.quiet())
            .child(text.clone());
        let sight = words(text, "search-note".to_owned());
        Some(self.sights.note(note, sight).into_any_element())
    }

    fn hits(
        &self,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let hit = Hit {
            look: look.clone(),
            sights: self.sights.clone(),
            view: cx.weak_entity(),
            found: Rc::clone(&self.finder.found),
            tray: self.tree.removals().tray().clone(),
            now: self.clock.now(),
            width: self.width(),
        };
        let below = self.keyboard.max(self.stand.insets.bottom);
        let extents = self.found_extents(&hit);
        let (pictured, seen) = (hit.pictured(), extents.clone());
        let scroll = self.finder.scroll.clone();
        let rows = VirtualRows::new(extents, move |range, _, _| hit.built(range));
        let list = div()
            .id("hits")
            .size_full()
            .overflow_y_scroll()
            .track_scroll(&self.finder.scroll)
            .child(rows)
            .child(div().h(px(TAIL)));
        let faded = Faded::new(list, fade::LIST, move |along| {
            let within = (&seen, f32::from(scroll.offset().y));
            let rows = rows_within(along, within, |range| pictured.built(range));
            rows.into_any_element()
        });
        div()
            .flex_1()
            .min_h_0()
            .mt(px(TOP))
            .mb(px(below))
            .child(faded)
            .into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use std::time::Duration;

    use crate::test_support::screen::Screen;
    use sheet::{Answer, KeyboardHolder};
    use ui::{Theme, ThemeMode};

    #[gpui::test]
    fn it_is_not_there_until_it_is_pulled_and_then_the_lists_are_not(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let has = |screen: &mut Screen<'_>, id: &str| {
            screen.elements().iter().any(|element| element.id == id)
        };
        assert!(!has(&mut screen, "search") && has(&mut screen, "hosts"));
        screen.pull_search();
        assert!(has(&mut screen, "search") && !has(&mut screen, "hosts"));
        assert_eq!(screen.ids("row"), Vec::<String>::new());
        screen.answer(&Answer::Keyboard {
            height: 500.0,
            duration: 0.25,
            curve: 7,
            holder: KeyboardHolder::Gpui,
        });
        screen.wait(Duration::from_secs(1));
        let last = screen.elements().into_iter().next_back();
        let end = last.map(|element| f32::from(element.frame.bottom()));
        assert!(end.is_some_and(|end| end <= 374.0), "{end:?}");
    }

    #[gpui::test]
    fn the_search_field_holds_the_line_that_is_typed(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.cx.update(|_, cx| {
            let dark = Theme::app(cx).with_mode(ThemeMode::Dark);
            dark.install(cx);
        });
        screen.pull_search();
        for (scale, field) in [(1.0, 52.0), (3.0, 68.0)] {
            screen
                .cx
                .update(|window, _| window.set_rem_size(px(16.0 * scale)));
            screen.refresh();
            assert_eq!(screen.raised(), [field], "at {scale}");
        }
    }
}
