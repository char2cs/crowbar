use gpui::{
    AnyElement, Context, FontWeight, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, div, px,
};
use sidebar::{ProjectId, Row};
use ui::Motion;

use crate::look::Look;
use crate::look::face::Face;
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::page::roster::Roster;
use crate::view::View;
use crate::view::draw::heading;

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
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        self.roster(space).sweep(now, motion);
        let roster = self.roster(space).clone();
        if roster.slips().is_empty() {
            return None;
        }
        let slips = roster.slips().iter().map(|slip| {
            let share = slip.share(now, motion);
            div()
                .h(look.points(PITCH * share))
                .flex_none()
                .overflow_hidden()
                .opacity(share)
                .child(self.busy_row((space, &slip.row), look, cx))
        });
        let slips: Vec<_> = slips.collect();
        let scroll = self.lots.entry(space.clone()).or_default();
        let lot = div()
            .id("lot")
            .relative()
            .max_h(look.points(LOT).min(px(LOT.max(look.height * LOT_SHARE))))
            .overflow_y_scroll()
            .track_scroll(scroll)
            .children(slips);
        let lot_sight = Sight::button(WORKING, Thing::Lot);
        let lot = self.sights.note(div().relative().child(lot), lot_sight);
        let head = roster.heading_share(now, motion);
        let section = div()
            .flex_none()
            .pb(px(self.foot() * head))
            .child(self.working_head(head, look))
            .child(lot);
        Some(section.into_any_element())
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
            .h(look.points(ROW))
            .mx(look.points(EDGE))
            .px(look.points(GAP))
            .gap(look.points(GAP))
            .rounded(look.points(CORNER))
            .active(move |style| style.bg(pressed))
            .on_click(cx.listener(move |view, _, _, cx| view.press_row((&space, &id, 0), cx)))
            .children(face.parts(look));
        let sight = Sight::button(row.shown_label(), thing).valued(face.words());
        self.sights.note(shell, sight).into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};

    use crate::test_support::rows::{home, working};
    use crate::test_support::screen::Screen;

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
        let heading = screen.element("working").frame;
        assert!(heading.top() >= px(168.0), "{heading:?}");
    }
}
