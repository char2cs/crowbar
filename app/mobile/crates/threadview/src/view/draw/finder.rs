use std::rc::Rc;

use gpui::{
    AnyElement, Context, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, div, px,
};
use ui::PartRole;
use ui::{Extents, Icon, IconName, VirtualRows};

use crate::look::Look;
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::view::View;
use crate::view::draw::rowset::hit::Hit;
use crate::view::draw::words;

const TOP: f32 = 4.0;
pub(crate) const FIELD: f32 = 52.0;
const FIELD_LINE: f32 = 20.0;
const FIELD_ROOM: f32 = 8.0;
const SIDE: f32 = 12.0;
const EDGE: f32 = 8.0;
const STEP: f32 = 18.0;
const GLASS: f32 = 20.0;
const CROSS: f32 = 16.0;
const FINGER: f32 = 44.0;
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
            .child(self.search_field(look, cx))
            .children(self.search_note(look, cx))
            .child(self.hits(look, cx));
        Some(finder.into_any_element())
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

    fn search_field(
        &self,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let field = div()
            .relative()
            .flex_1()
            .min_w_0()
            .child(self.finder.field.clone());
        let text = self.finder.field.read(cx).text().to_owned();
        let field_sight = Sight::new(
            "Search threads",
            PartRole::Search,
            Thing::Other("search".to_owned()),
        )
        .valued(Some(text).filter(|text| !text.is_empty()));
        div()
            .flex()
            .flex_none()
            .items_center()
            .h(px(FIELD).max(look.points(FIELD_LINE) + px(FIELD_ROOM)))
            .mx(px(SIDE))
            .pl(px(SIDE + TOP))
            .gap(px(EDGE))
            .rounded_full()
            .bg(look.raised())
            .child(
                Icon::new(IconName::MagnifyingGlass)
                    .size(px(GLASS))
                    .color(look.quiet()),
            )
            .child(self.sights.note(field, field_sight))
            .child(self.search_end(look, cx))
            .into_any_element()
    }

    fn search_end(
        &self,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let label = match self.finder.field.read(cx).text() {
            "" => "Cancel",
            _ => "Clear",
        };
        let cross = div()
            .id("shut")
            .relative()
            .size(px(FINGER))
            .flex()
            .flex_none()
            .items_center()
            .justify_center()
            .on_click(cx.listener(|view, _, _, cx| view.clear_or_shut(cx)))
            .child(Icon::new(IconName::X).size(px(CROSS)).color(look.quiet()));
        let sight = Sight::button(label, Thing::Other("search-end".to_owned()));
        self.sights.note(cross, sight).into_any_element()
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
        let rows = VirtualRows::new(extents, move |range, _, _| {
            let shown = hit.found.get(range).unwrap_or_default();
            shown.iter().map(|found| hit.drawn(found)).collect()
        });
        div()
            .id("hits")
            .flex_1()
            .min_h_0()
            .mt(px(TOP))
            .mb(px(below))
            .overflow_y_scroll()
            .track_scroll(&self.finder.scroll)
            .child(rows)
            .child(div().h(px(TAIL)))
            .into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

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
                .update(|window, _| window.set_rem_size(gpui::px(16.0 * scale)));
            screen.refresh();
            assert_eq!(screen.raised(), [field], "at {scale}");
        }
    }
}
