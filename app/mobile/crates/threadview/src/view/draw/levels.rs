use std::rc::Rc;

use gpui::{
    AnyElement, Context, Div, InteractiveElement, IntoElement, ParentElement, Stateful,
    StatefulInteractiveElement, Styled, div, px,
};
use sheet::Insets;
use sidebar::DropMode;
use stage::LevelPlace;
use ui::{Motion, VirtualRows};

use crate::look::Look;
use crate::look::along::along;
use crate::page::Page;
use crate::page::place::Place;
use crate::view::View;
use crate::view::carry::spread::Spread;
use crate::view::draw::fade;
use crate::view::draw::fade::faded::Faded;
use crate::view::draw::fade::rows::rows_within;
use crate::view::draw::fade::seen::Seen;
use crate::view::draw::rowset::Rowset;
use crate::view::draw::rowset::marks::Marks;
use crate::view::draw::{HEADER, grown};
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
        let spot = self.spot(place.level).filter(|_| place.level > 0);
        let content = match spot {
            None => self.home(look, cx),
            Some(spot) => {
                let (list, seen) = self.leaf((&spot, at), look, cx);
                let list = list.child(self.tail(&spot));
                self.faded((list, seen), look)
            },
        };
        let Insets { left, right, .. } = self.stand.insets;
        let within = div()
            .relative()
            .h_full()
            .ml(px(left))
            .w(px(place.width - left - right));
        let clip = div()
            .absolute()
            .top_0()
            .bottom_0()
            .left(px(place.x - self.stand.x))
            .w(px(shown))
            .overflow_hidden()
            .opacity(1.0 - place.shade)
            .child(within.child(content));
        Some(clip.into_any_element())
    }

    fn home(
        &mut self,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let width = self.width();
        let position = self.spaces.position(self.clock.now());
        let spaces = self.shelf.spaces().to_vec();
        if spaces.is_empty() {
            let (spot, page) = self.without_spaces(width, look);
            let rows = Rowset::new((spot, page), look, &self.sights, cx.weak_entity());
            return div()
                .size_full()
                .pt(px(self.stand.insets.top + grown(HEADER, look)))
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
            let (list, working) = self.home_page(&spot, look, cx);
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

    fn home_page(
        &mut self,
        spot: &Spot,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> (AnyElement, Option<AnyElement>) {
        let (list, seen) = self.leaf((spot, 0), look, cx);
        if self.ends_the_list(&spot.space, look) {
            let section = self.working_at_the_end(&spot.space, look, cx);
            let list = self.below_the_header(look).child(list.children(section));
            return (list.into_any_element(), None);
        }
        let list = list.child(self.tail(spot));
        let list = self.faded((list, seen), look);
        (list, self.working(&spot.space, look, cx))
    }

    fn below_the_header(
        &self,
        look: &Look,
    ) -> Div {
        let top = self.stand.insets.top + grown(HEADER, look);
        let place = div().absolute().left_0().right_0().bottom_0();
        place.top(px(top))
    }

    fn faded(
        &self,
        (list, seen): (Stateful<Div>, Seen),
        look: &Look,
    ) -> AnyElement {
        let faded = Faded::new(list, fade::LIST, move |along| {
            let scrolled = f32::from(seen.scroll.offset().y);
            let within = (&seen.extents, scrolled);
            let rows = rows_within(along, within, |range| seen.rows.built(range));
            rows.into_any_element()
        });
        self.below_the_header(look).child(faded).into_any_element()
    }

    fn tail(
        &mut self,
        spot: &Spot,
    ) -> Div {
        let is_at_work = self.is_at_work(&spot.space);
        let tail = match (&spot.place, is_at_work) {
            (Place::Home, true) => OVER_WORKING,
            _ => TAIL + self.stand.insets.bottom,
        };
        div().h(px(tail))
    }

    fn leaf(
        &mut self,
        (spot, at): (&Spot, usize),
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> (Stateful<Div>, Seen) {
        let page = self.page(spot, self.width(), look);
        let spread = self.spread_on((spot, &page), cx);
        let extents = spread
            .as_ref()
            .map_or_else(|| page.extents.clone(), |spread| spread.extents());
        let scroll = self.scrolls.entry(spot.clone()).or_default();
        let scroll = scroll.clone();
        let marks = self.marks(at);
        let rows = Rowset::new((spot.clone(), page), look, &self.sights, cx.weak_entity());
        let rows = rows.marked(marks).spread(spread);
        let seen = Seen {
            extents: extents.clone(),
            scroll: scroll.clone(),
            rows: rows.pictured(),
        };
        let list = div()
            .id(("list", at))
            .size_full()
            .overflow_y_scroll()
            .track_scroll(&scroll)
            .child(VirtualRows::new(extents, move |range, _, _| {
                rows.built(range)
            }));
        (list, seen)
    }

    fn spread_on(
        &self,
        (spot, page): (&Spot, &Page),
        cx: &Context<'_, Self>,
    ) -> Option<Rc<Spread>> {
        let parting = self
            .parting()
            .filter(|parting| parting.space == spot.space)?;
        let openings = parting.shares(self.clock.now(), Motion::of(cx));
        Some(Rc::new(Spread::of((page, &spot.place), parting, openings)))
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
        let aim = self
            .carried
            .as_ref()
            .and_then(|carried| carried.aim.as_ref());
        let hint = aim.and_then(|aim| aim.hint.as_ref());
        let into = hint.filter(|hint| hint.mode == DropMode::Into);
        Marks {
            level,
            read: self.shelf.current().cloned().zip(Some(self.stand.read)),
            entered: entered.zip(Some(self.stand.share_above(at))),
            nest: into.map(|hint| hint.row.clone()),
            now,
            tray: tray.clone(),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext, point, px};
    use sidebar::{ProjectId, RowId};

    use crate::test_support::rows::thread;
    use crate::test_support::screen::{HEIGHT, Screen};
    use crate::test_support::shell::{Shell, project};
    use crate::view::event::Event;

    #[gpui::test]
    fn both_pages_are_drawn_while_one_slides_over_the_other(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.press("row home ideas");
        screen.stand_between((0, -60.0), (1, 200.0));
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

    fn washes(
        screen: &mut Screen<'_>,
        height: gpui::Pixels,
    ) -> Vec<(f32, f32)> {
        let scale = screen.cx.update(|window, _| window.scale_factor());
        let quads = screen.cx.update(|window, _| window.painted_quads());
        let washes = quads.into_iter();
        let washes = washes.filter(|quad| quad.bounds.size.height == height.scale(scale));
        let shown = washes.map(|quad| {
            let end = quad.content_mask.bounds.bottom().as_f32() / scale;
            (end, quad.background.as_solid().map_or(0.0, |fill| fill.a))
        });
        shown.collect()
    }

    #[gpui::test]
    fn the_last_row_fades_out_and_is_still_pressed_once(cx: &mut TestAppContext) {
        let rows = (0..40).map(|at| thread(&format!("t{at}"), 0, "Sync"));
        let shell = Shell::new(vec![(project("here", "home"), rows.collect())]);
        shell.current.replace(Some(RowId::from("t14")));
        let mut screen = Screen::open(cx, shell);
        let row = screen.element("row home t14").frame;
        let drawn = washes(&mut screen, row.size.height);
        let whole = drawn.iter().map(|(_, ink)| *ink).fold(0.0, f32::max);
        let (solid, faint): (Vec<_>, Vec<_>) = drawn.iter().partition(|(_, ink)| *ink >= whole);
        let end = solid.iter().map(|(end, _)| *end).fold(0.0, f32::max);
        assert!((end - (HEIGHT - 26.0)).abs() < 0.5, "{end}");
        let faintest = faint.iter().map(|(_, ink)| *ink).fold(whole, f32::min);
        assert!(faintest < whole / 2.0, "{faint:?}");
        assert!(faint.iter().all(|(end, _)| *end > HEIGHT - 26.0));
        let told = screen.told.borrow().len();
        let at = point(px(200.0), px(HEIGHT - 13.0));
        screen.cx.simulate_click(at, Modifiers::default());
        let opened = Event::OpenThread {
            space: ProjectId::from("home"),
            row: RowId::from("t14"),
        };
        assert_eq!(screen.told.borrow()[told..], [opened]);
    }
}
