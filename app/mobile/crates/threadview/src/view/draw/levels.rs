use gpui::{
    AnyElement, Context, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, div, px,
};
use stage::LevelPlace;
use ui::VirtualRows;

use crate::look::Look;
use crate::look::along::along;
use crate::page::place::Place;
use crate::view::View;
use crate::view::draw::HEADER;
use crate::view::draw::rowset::Rowset;
use crate::view::draw::rowset::marks::Marks;
use crate::view::spot::Spot;

const FALL: f32 = 70.0;
const FADE: f32 = 1.5;
const TAIL: f32 = 112.0;
const OVER_WORKING: f32 = 26.0;
const FOOT: f32 = 104.0;
const GONE: f32 = 0.999;

impl View {
    pub(crate) fn levels(
        &mut self,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let sought = self.finder.slide.position(self.clock.now()).max(0.0);
        let shown = 1.0 - sought * FADE;
        if shown <= 0.0 {
            return None;
        }
        let places = self.stand.levels.clone();
        let drawn: Vec<AnyElement> = places
            .iter()
            .enumerate()
            .filter_map(|(at, place)| self.level((at, place), look, cx))
            .collect();
        let levels = div()
            .absolute()
            .left_0()
            .top(px(sought * FALL))
            .size_full()
            .opacity(shown)
            .children(drawn);
        Some(levels.into_any_element())
    }

    fn level(
        &mut self,
        (at, place): (usize, &LevelPlace),
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let shown = self.stand.uncovered(at);
        if shown <= 0.0 {
            return None;
        }
        let content = match place.level {
            0 => self.home(place.width, look, cx),
            level => {
                let spot = self.spot(level)?;
                self.leaf((&spot, at), look, cx)
            },
        };
        let clip = div()
            .absolute()
            .top_0()
            .bottom_0()
            .left(px(place.x - self.stand.x))
            .w(px(shown))
            .overflow_hidden()
            .opacity(1.0 - place.shade)
            .child(div().h_full().w(px(place.width)).relative().child(content));
        Some(clip.into_any_element())
    }

    fn home(
        &mut self,
        width: f32,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let position = self.spaces.position(self.clock.now());
        let spaces = self.shelf.spaces().to_vec();
        if spaces.is_empty() {
            let (spot, page) = self.without_spaces(look);
            let rows = Rowset::new((spot, page), look, &self.sights, cx.weak_entity());
            return div()
                .size_full()
                .pt(px(self.stand.insets.top + HEADER))
                .child(rows.whole())
                .into_any_element();
        }
        let beside = spaces.iter().enumerate().filter_map(|(at, space)| {
            let away = along(at) - position;
            let (space, place) = (space.id.clone(), Place::Home);
            let spot = Spot { space, place };
            (away.abs() < GONE).then_some((away, spot))
        });
        let near: Vec<(f32, Spot)> = beside.collect();
        let pages = near.into_iter().map(|(away, spot)| {
            let list = self.leaf((&spot, 0), look, cx);
            let working = self.working(&spot.space, look, cx);
            div()
                .absolute()
                .top_0()
                .left(px(away * width))
                .size_full()
                .flex()
                .flex_col()
                .child(div().flex_1().min_h_0().relative().child(list))
                .children(working)
        });
        let pages: Vec<_> = pages.collect();
        div().size_full().children(pages).into_any_element()
    }

    fn leaf(
        &mut self,
        (spot, at): (&Spot, usize),
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let page = self.page(spot, look);
        let extents = page.extents.clone();
        let scroll = self.scrolls.entry(spot.clone()).or_default();
        let scroll = scroll.clone();
        let marks = self.marks(at);
        let rows = Rowset::new((spot.clone(), page), look, &self.sights, cx.weak_entity());
        let rows = rows.marked(marks);
        let is_at_work = self.is_at_work(&spot.space);
        let tail = match (&spot.place, is_at_work) {
            (Place::Home, true) => OVER_WORKING,
            _ => TAIL + self.stand.insets.bottom,
        };
        div()
            .id(("list", at))
            .absolute()
            .left_0()
            .right_0()
            .bottom_0()
            .top(px(self.stand.insets.top + HEADER))
            .overflow_y_scroll()
            .track_scroll(&scroll)
            .child(VirtualRows::new(extents, move |range, _, _| {
                rows.built(range)
            }))
            .child(div().h(px(tail)))
            .into_any_element()
    }

    pub(crate) fn foot(&self) -> f32 {
        FOOT + self.stand.insets.bottom
    }

    fn marks(
        &self,
        at: usize,
    ) -> Marks {
        let now = self.clock.now();
        let tray = self.tree.removals().tray();
        let level = self.stand.levels.get(at).map_or(0, |place| place.level);
        let entered = self.path.get(usize::from(level)).cloned();
        let carried = self.carried.as_ref();
        Marks {
            read: self.shelf.current().cloned().zip(Some(self.stand.read)),
            entered: entered.zip(Some(self.stand.share_above(at))),
            lifted: carried.map(|carried| carried.row.id.clone()),
            hint: carried.and_then(|carried| carried.aim.as_ref()?.hint.clone()),
            now,
            tray: tray.clone(),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use super::*;
    use crate::test_support::screen::{Screen, WIDTH};
    use crate::view::stand::Stand;

    #[gpui::test]
    fn both_pages_are_drawn_while_one_slides_over_the_other(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.press("row home ideas");
        let place = |level, x| LevelPlace {
            level,
            x,
            width: WIDTH,
            shade: 0.0,
        };
        let stand = Stand {
            level: 1,
            levels: vec![place(0, -60.0), place(1, 200.0)],
            ..Stand::default()
        };
        screen
            .view
            .update(screen.cx, |view, cx| view.stand(stand, cx));
        screen.draw();
        let rows = screen.ids("row");
        assert_eq!(
            rows,
            [
                "home crowbar",
                "home ideas",
                "home locks",
                "home game",
                "home map"
            ]
        );
        let under = screen.element("row home crowbar").frame;
        assert!(under.right() <= px(200.0), "{under:?}");
        assert!(screen.element("row home game").frame.left() >= px(200.0));
    }
}
