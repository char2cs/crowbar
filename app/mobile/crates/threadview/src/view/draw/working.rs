use gpui::{
    AnyElement, Context, Div, FontWeight, InteractiveElement, IntoElement, ParentElement, Pixels,
    StatefulInteractiveElement, Styled, div, px,
};
use sidebar::{ProjectId, RemovalTray, Row};
use ui::Motion;

use crate::look::Look;
use crate::look::face::Face;
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::page::roster::Roster;
use crate::view::View;
use crate::view::draw::rowset::leaving::Leaving;
use crate::view::draw::{HEADER, grown, heading};

const HEAD: f32 = 36.0;
const LABEL: f32 = 13.0;
const LABEL_LINE: f32 = 20.0;
const SIDE: f32 = 16.0;
const EDGE: f32 = 8.0;
const GAP: f32 = 12.0;
const ROW: f32 = 50.0;
const PITCH: f32 = 52.0;
const LOT: f32 = 236.0;
const LOT_SHARE: f32 = 0.4;
const CORNER: f32 = 15.0;
const RULE: f32 = 0.14;
const WORKING: &str = "Working";
const KEEP: &str = "keep working";

impl View {
    pub(crate) fn is_at_work(
        &mut self,
        space: &ProjectId,
    ) -> bool {
        !self.roster(space).slips().is_empty()
    }

    pub(crate) fn working(
        &mut self,
        space: &ProjectId,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let (head, slips) = self.at_work(space, look, cx)?;
        let scroll = self.lots.entry(space.clone()).or_default();
        let lot = div()
            .id("lot")
            .relative()
            .max_h(lot_cap(look))
            .overflow_y_scroll()
            .track_scroll(scroll)
            .children(slips);
        let lot_sight = Sight::button(WORKING, Thing::Lot);
        let lot = self.sights.note(div().relative().child(lot), lot_sight);
        let section = self.section(head, look).child(lot);
        Some(section.into_any_element())
    }

    pub(crate) fn working_at_the_end(
        &mut self,
        space: &ProjectId,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let (head, slips) = self.at_work(space, look, cx)?;
        let section = self.section(head, look).children(slips);
        Some(section.into_any_element())
    }

    pub(crate) fn ends_the_list(
        &mut self,
        space: &ProjectId,
        look: &Look,
    ) -> bool {
        let slips = self.roster(space).slips().to_vec();
        if slips.is_empty() {
            return false;
        }
        let pitches = slips.iter().map(|slip| self.pitch(&slip.row, look));
        let rows = look.points(pitches.sum()).min(lot_cap(look));
        let taken = f32::from(look.points(HEAD) + rows);
        let above = self.stand.insets.top + grown(HEADER, look);
        let room = look.height - above - self.foot();
        taken > room / 2.0
    }

    fn at_work(
        &mut self,
        space: &ProjectId,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> Option<(f32, Vec<AnyElement>)> {
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        self.roster(space).sweep(now, motion);
        let roster = self.roster(space).clone();
        if roster.slips().is_empty() {
            return None;
        }
        let slips = roster.slips().iter().map(|slip| {
            let share = slip.share(now, motion);
            div()
                .h(look.points(self.pitch(&slip.row, look) * share))
                .flex_none()
                .overflow_hidden()
                .opacity(share)
                .child(self.busy_row((space, &slip.row), look, cx))
                .into_any_element()
        });
        let slips = slips.collect();
        Some((roster.heading_share(now, motion), slips))
    }

    fn section(
        &self,
        head: f32,
        look: &Look,
    ) -> Div {
        div()
            .flex_none()
            .pb(px(self.foot() * head))
            .child(self.working_head(head, look))
    }

    fn pitch(
        &self,
        row: &Row,
        look: &Look,
    ) -> f32 {
        let room = self.width() - 2.0 * EDGE * look.scale - 2.0 * GAP;
        Face::of(row).height(look, room, PITCH)
    }

    fn roster(
        &mut self,
        space: &ProjectId,
    ) -> &mut Roster {
        let tree = self.shelf.tree(space);
        let resting = || Roster::resting(&tree.rows);
        self.rosters.entry(space.clone()).or_insert_with(resting)
    }

    fn working_head(
        &self,
        share: f32,
        look: &Look,
    ) -> AnyElement {
        let label = div()
            .text_size(Look::size(LABEL))
            .line_height(look.points(LABEL_LINE))
            .font_weight(FontWeight::MEDIUM)
            .text_color(look.quiet())
            .child(WORKING);
        let rule = div().flex_1().h(px(1.0)).bg(look.ink().opacity(RULE));
        let head = div()
            .relative()
            .h(look.points(HEAD * share))
            .opacity(share)
            .overflow_hidden()
            .mx(look.points(SIDE))
            .gap(look.points(GAP))
            .flex()
            .items_center()
            .child(label)
            .child(rule);
        let sight = heading(WORKING, "working".to_owned());
        self.sights.note(head, sight).into_any_element()
    }

    fn leaving(
        &self,
        row: &Row,
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> Option<impl IntoIterator<Item = AnyElement> + use<>> {
        let hold = self.tree.removals().tray().get(&row.id)?;
        let left = hold.drain(self.clock.now(), RemovalTray::DRAIN);
        let view = cx.weak_entity();
        let leaving = Leaving {
            look,
            sights: &self.sights,
            view: &view,
            keeps: KEEP,
        };
        Some(leaving.parts(row, left))
    }

    fn busy_row(
        &self,
        (space, row): (&ProjectId, &Row),
        look: &Look,
        cx: &Context<'_, Self>,
    ) -> AnyElement {
        let thing = Thing::Working(space.clone(), row.id.clone());
        let (space, id) = (space.clone(), row.id.clone());
        let pressed = look.pressed();
        let face = Face::of(row);
        let shell = div()
            .id(gpui::SharedString::from(thing.id()))
            .relative()
            .flex()
            .items_center()
            .h(look.points(self.pitch(row, look) - (PITCH - ROW)))
            .mx(look.points(EDGE))
            .px(px(GAP))
            .gap(px(GAP))
            .rounded(look.points(CORNER))
            .active(move |style| style.bg(pressed));
        if let Some(leaving) = self.leaving(row, look, cx) {
            return shell.overflow_hidden().children(leaving).into_any_element();
        }
        let shell = shell
            .on_click(cx.listener(move |view, _, _, cx| view.press_row((&space, &id, 0), cx)))
            .children(face.parts(look));
        let sight = Sight::button(row.shown_label(), thing).valued(face.words());
        self.sights.note(shell, sight).into_any_element()
    }
}

fn lot_cap(look: &Look) -> Pixels {
    let share = px(LOT.max(look.height * LOT_SHARE));
    look.points(LOT).min(share)
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{
        Modifiers, ScrollDelta, ScrollEvent, ScrollSource, TestAppContext, TouchPhase, point, px,
    };
    use sidebar::{RemovalTray, RowId};

    use crate::test_support::rows::{home, thread, working};
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    const HALFWAY: Duration = Duration::from_millis(60);
    const DONE: Duration = Duration::from_millis(300);

    #[gpui::test]
    fn a_thread_comes_into_working_and_leaves_it_with_the_section(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        assert_eq!(screen.ids("working"), Vec::<String>::new());
        screen.shell.put("home", &working(home(), &["dark"]));
        screen.refresh();
        screen.cx.executor().advance_clock(DONE);
        screen.draw();
        assert_eq!(screen.ids("working"), ["home dark"]);
        let whole = screen.element("working home dark").frame.size.height;
        assert!(whole > px(44.0), "{whole}");
        assert_eq!(
            screen.element("working home dark").value.as_deref(),
            Some("Working")
        );
        screen.shell.put("home", &home());
        screen.refresh();
        screen.cx.executor().advance_clock(HALFWAY);
        screen.draw();
        let shrunk = screen.element("working home dark").frame.size.height;
        assert!(shrunk < whole && shrunk > px(0.0), "{shrunk}");
        screen.cx.executor().advance_clock(DONE);
        screen.draw();
        assert_eq!(screen.ids("working"), Vec::<String>::new());
        let is_heading = |id: &str| id == "working";
        assert!(!screen.elements().iter().any(|one| is_heading(&one.id)));
    }

    #[gpui::test]
    fn the_section_leaves_the_header_free_in_large_text(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let busy = ["dark", "map", "locks"];
        screen.shell.put("home", &working(home(), &busy));
        screen.cx.simulate_resize(gpui::size(px(402.0), px(700.0)));
        screen
            .cx
            .update(|window, _| window.set_rem_size(px(16.0 * 3.0)));
        screen.refresh();
        screen.cx.executor().advance_clock(DONE);
        screen.draw();
        scroll_to_the_end(&mut screen);
        let shown = screen.elements().into_iter();
        let section = shown.filter(|element| element.id.starts_with("working "));
        let tops: Vec<_> = section.map(|element| element.frame.top()).collect();
        assert_ne!(tops.len(), 0);
        assert!(tops.iter().all(|top| *top >= px(168.0)), "{tops:?}");
    }

    fn removing(cx: &mut TestAppContext) -> Screen<'_> {
        let shell = Shell::new(vec![(project("here", "home"), working(home(), &["dark"]))]);
        let mut screen = Screen::open(cx, shell);
        assert_eq!(screen.ids("working"), ["home dark"]);
        let row = RowId::from("dark");
        screen
            .view
            .update(screen.cx, |view, cx| view.request_removal(&row, cx));
        screen.draw();
        screen
    }

    #[gpui::test]
    fn a_thread_on_its_way_out_can_be_kept_where_it_works(cx: &mut TestAppContext) {
        let mut screen = removing(cx);
        assert_eq!(screen.ids("working"), Vec::<String>::new());
        assert_eq!(screen.element("keep working dark").label, "Keep Dark mode");
        screen.press("keep working dark");
        assert_eq!(screen.ids("working"), ["home dark"]);
        screen.wait(RemovalTray::DRAIN);
        assert_eq!(*screen.shell.sent.borrow(), []);
    }

    #[gpui::test]
    fn a_thread_whose_time_is_over_leaves_working_unless_it_is_refused(cx: &mut TestAppContext) {
        const CASES: [(Option<&str>, usize); 2] = [(None, 0), (Some("It has changes"), 1)];
        for (reason, left) in CASES {
            let mut screen = removing(cx);
            screen.shell.refusal.replace(reason.map(str::to_owned));
            screen.wait(RemovalTray::DRAIN);
            screen.wait(DONE);
            assert_eq!(screen.ids("keep"), Vec::<String>::new());
            assert_eq!(screen.ids("working").len(), left, "{reason:?}");
        }
    }

    fn busy_in(
        cx: &mut TestAppContext,
        (scale, busy): (f32, usize),
    ) -> Screen<'_> {
        let rows = (0..10).map(|at| thread(&format!("t{at}"), 0, "Sync"));
        let ids: Vec<String> = (0..busy).map(|at| format!("t{at}")).collect();
        let ids: Vec<&str> = ids.iter().map(String::as_str).collect();
        let rows = working(rows.collect(), &ids);
        let shell = Shell::new(vec![(project("here", "home"), rows)]);
        let mut screen = Screen::open(cx, shell);
        screen
            .cx
            .update(|window, _| window.set_rem_size(px(16.0 * scale)));
        screen.refresh();
        screen.wait(DONE);
        screen
    }

    fn is_shown(
        screen: &mut Screen<'_>,
        id: &str,
    ) -> bool {
        screen.elements().iter().any(|element| element.id == id)
    }

    fn scroll_to_the_end(screen: &mut Screen<'_>) {
        screen.cx.simulate_event(ScrollEvent {
            position: point(px(200.0), px(400.0)),
            delta: ScrollDelta::Pixels(point(px(0.0), px(-9000.0))),
            modifiers: Modifiers::default(),
            touch_phase: TouchPhase::Moved,
            source: ScrollSource::Touch,
        });
        screen.draw();
    }

    #[gpui::test]
    fn what_would_take_half_of_the_list_is_its_end_instead(cx: &mut TestAppContext) {
        let cases = [
            ((1.0, 2), false),
            ((1.0, 10), false),
            ((53.0 / 17.0, 2), true),
            ((53.0 / 17.0, 8), true),
        ];
        for (size, is_at_the_end) in cases {
            let mut screen = busy_in(cx, size);
            assert_eq!(!is_shown(&mut screen, "working"), is_at_the_end, "{size:?}");
            let first = screen.element("row home t0").frame;
            screen.draw();
            assert_eq!(screen.element("row home t0").frame, first, "{size:?}");
            scroll_to_the_end(&mut screen);
            let at_the_end = screen.ids("working");
            assert!(!at_the_end.is_empty(), "{size:?}");
        }
    }
}
