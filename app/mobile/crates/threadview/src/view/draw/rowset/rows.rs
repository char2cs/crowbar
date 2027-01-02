use gpui::{
    AnyElement, Div, InteractiveElement, IntoElement, ParentElement, Stateful,
    StatefulInteractiveElement, Styled, div, prelude::FluentBuilder as _, px,
};
use sidebar::Row;
use slotview::Badges;
use ui::{Icon, IconName, PartState};

use crate::look::Look;
use crate::look::face::Face;
use crate::look::face::fit::seat::Seat;
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::page::tally::Tally;
use crate::view::draw::rowset::leaving::Leaving;
use crate::view::draw::rowset::tall::{
    COUNT, FINGER, GAP, ICON, SIDE, SMALL, STEP, end_of, head_label, room, room_of_a_head,
};
use crate::view::draw::rowset::{Rowset, tell};

pub(crate) const ROW: f32 = 50.0;
pub(crate) const PLACE: f32 = 54.0;
const HEAD: f32 = 40.0;
const CORNER: f32 = 15.0;
const MARGINS: f32 = 2.0;
const FADED: f32 = 0.35;
const FILLED: &str = "-fill";
pub(crate) const BAR: f32 = 2.0;

impl Rowset {
    pub(super) fn heading(
        &self,
        row: &Row,
        line: usize,
    ) -> AnyElement {
        let look = &self.look;
        let lead = Badges::new(&row.badges).lead();
        let named = lead.and_then(|badge| outlined(badge.icon.as_deref()?));
        let icon = Icon::new(named.unwrap_or(IconName::GitFork))
            .size(look.picture(ICON))
            .color(look.quiet());
        let name = head_label(row, look).drawn(look, room_of_a_head(self.page.width(), look));
        let height = self.shell_height(line, PLACE) - (PLACE - HEAD - 2.0 * BAR);
        let head = self
            .pressable(row, 0, height)
            .mt(look.points(SIDE))
            .child(icon)
            .child(name.min_w_0().text_color(look.quiet()));
        let sight = Sight::button(row.shown_label(), self.thing(row)).in_state(unavailable(row));
        self.sights.note(head, sight).into_any_element()
    }

    pub(super) fn thread(
        &self,
        row: &Row,
        indent: u8,
        line: usize,
    ) -> AnyElement {
        let face = Face::of(row);
        let shell = self.pressable(row, indent, self.shell_height(line, ROW));
        let seat = Seat {
            room: room(indent, (self.page.width(), &self.look)),
            end: 0.0,
        };
        let shell = shell.children(face.parts(&self.look, seat, None));
        let sight = Sight::button(row.shown_label(), self.thing(row))
            .valued(face.words())
            .in_state(self.selection(&row.id))
            .in_state(unavailable(row));
        self.sights.note(shell, sight).into_any_element()
    }

    pub(super) fn folder(
        &self,
        row: &Row,
        (indent, line): (u8, usize),
        tally: Tally,
    ) -> AnyElement {
        let look = &self.look;
        let face = Face::tallied(row, tally);
        let count = (tally.threads > 0).then(|| tally.threads.to_string());
        let end = div()
            .flex()
            .flex_none()
            .items_center()
            .gap(px(GAP))
            .text_size(Look::size(COUNT))
            .text_color(look.quiet())
            .children(count.clone())
            .child(
                Icon::new(IconName::CaretRight)
                    .size(look.picture(SMALL))
                    .color(look.quiet()),
            );
        let end = match (&row.view, tally.threads) {
            (None, _) | (_, 0) => end.into_any_element(),
            _ => self.inside(row, end),
        };
        let seat = Seat {
            room: room(indent, (self.page.width(), look)),
            end: end_of((row, tally), look),
        };
        let shell = self
            .pressable(row, indent, self.shell_height(line, PLACE))
            .children(face.parts(look, seat, Some(end)));
        let threads = count.map(|count| match tally.threads {
            1 => "1 thread".to_owned(),
            _ => format!("{count} threads"),
        });
        let told: Vec<String> = threads.into_iter().chain(face.words()).collect();
        let sight = Sight::button(row.shown_label(), self.thing(row))
            .valued((!told.is_empty()).then(|| told.join(", ")))
            .in_state(unavailable(row));
        self.sights.note(shell, sight).into_any_element()
    }

    pub(super) fn gone(
        &self,
        row: &Row,
        indent: u8,
        line: usize,
    ) -> AnyElement {
        let marks = self.marks.as_ref();
        let left = marks.map_or(0.0, |marks| marks.drain(&row.id));
        let leaving = Leaving {
            look: &self.look,
            sights: &self.sights,
            view: &self.view,
        };
        let room = room(indent, (self.page.width(), &self.look));
        self.shell(row, indent, self.shell_height(line, ROW))
            .overflow_hidden()
            .children(leaving.parts(row, (left, room)))
            .into_any_element()
    }

    pub(super) fn shell_height(
        &self,
        line: usize,
        usual: f32,
    ) -> f32 {
        let tall = self.page.heights.get(line).filter(|_| self.look.is_huge());
        tall.map_or(usual, |tall| BAR.mul_add(-MARGINS, tall / self.look.scale))
    }

    fn inside(
        &self,
        row: &Row,
        end: Div,
    ) -> AnyElement {
        let (view, id) = (self.view.clone(), row.id.clone());
        let page = self.level();
        let button = end
            .id("inside")
            .relative()
            .justify_end()
            .h_full()
            .min_w(px(FINGER))
            .on_click(move |_, _, cx| {
                cx.stop_propagation();
                tell(&view, cx, |view, cx| view.open_rows((&id, page), cx));
            });
        let sight = Sight::button(
            format!("Threads in {}", row.shown_label()),
            Thing::Other(format!("inside {}", row.id.as_str())),
        );
        self.sights.note(button, sight).into_any_element()
    }

    fn pressable(
        &self,
        row: &Row,
        indent: u8,
        height: f32,
    ) -> Stateful<Div> {
        let (view, id) = (self.view.clone(), row.id.clone());
        let space = self.spot.space.clone();
        let page = self.level();
        let pressed = self.look.pressed();
        self.shell(row, indent, height)
            .active(move |style| style.bg(pressed))
            .on_click(move |_, _, cx| {
                let pressed = (&space, &id, page);
                tell(&view, cx, |view, cx| view.press_row(pressed, cx));
            })
    }

    fn shell(
        &self,
        row: &Row,
        indent: u8,
        height: f32,
    ) -> Stateful<Div> {
        let look = &self.look;
        let marks = self.marks.as_ref();
        let wash = marks.map_or(0.0, |marks| marks.wash(&row.id));
        let nest = marks.and_then(|marks| marks.nest.as_ref());
        let shell = div()
            .id(gpui::SharedString::from(row.id.as_str().to_owned()))
            .relative()
            .flex()
            .items_center()
            .h(look.points(height))
            .my(look.points(BAR))
            .mr(look.points(SIDE))
            .ml(look.points(STEP.mul_add(f32::from(indent), SIDE)))
            .px(px(GAP))
            .gap(px(GAP))
            .rounded(look.points(CORNER))
            .when(wash > 0.0, |shell| shell.bg(look.marked(wash)))
            .when(row.greyed, |shell| shell.opacity(FADED));
        if nest != Some(&row.id) {
            return shell;
        }
        shell.bg(look.palette.sidebar_drop_nest())
    }

    fn thing(
        &self,
        row: &Row,
    ) -> Thing {
        Thing::Row(self.spot.space.clone(), row.id.clone())
    }
}

fn unavailable(row: &Row) -> Option<PartState> {
    row.greyed.then_some(PartState::Disabled)
}

fn outlined(icon: &str) -> Option<IconName> {
    IconName::named(icon.strip_suffix(FILLED).unwrap_or(icon))
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use sheet::Insets;
    use sidebar::{Attention, Row, RowId};
    use ui::{IconName, PartState, Theme};

    use crate::test_support::rows::{home, working};
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_folder_tells_its_count_and_what_happens_in_it(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let mut rows = working(home(), &["dark"]);
        rows.iter_mut()
            .filter(|row| row.id.as_str() == "map")
            .for_each(|row| row.attention = Attention::Needed);
        screen.shell.put("home", &rows);
        screen.refresh();
        for (id, told) in [
            ("row home crowbar", "4 threads, Working"),
            ("row home ideas", "2 threads, Waiting for you"),
        ] {
            assert_eq!(screen.element(id).value.as_deref(), Some(told));
        }
    }

    #[gpui::test]
    fn a_folder_holds_all_it_shows_in_the_largest_text_on_a_narrow_phone(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let mut rows = working(home(), &["dark"]);
        rows.iter_mut()
            .filter(|row| row.id.as_str() == "crowbar")
            .for_each(|row| row.view = Some("board".to_owned()));
        screen.shell.put("home", &rows);
        let bare = Insets {
            top: 0.0,
            left: 0.0,
            bottom: 0.0,
            right: 0.0,
        };
        screen.stand_on(0, (320.0, bare));
        screen
            .cx
            .update(|window, _| window.set_rem_size(px(16.0 * Theme::LARGEST_TEXT_SCALE)));
        screen.refresh();
        let row = screen.element("row home crowbar").frame;
        let end = screen.element("inside crowbar").frame;
        assert!(end.right() < row.right(), "{end:?} in {row:?}");
    }

    #[gpui::test]
    fn the_open_thread_is_marked(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.shell.current.replace(Some(RowId::from("locks")));
        screen.refresh();
        assert_eq!(
            screen.element("row home locks").states,
            [PartState::Selected]
        );
        assert_eq!(screen.element("row home ideas").states, []);
    }

    #[gpui::test]
    fn a_greyed_row_is_read_as_one_that_cannot_be_opened(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let mut rows = home();
        let greyed = |row: &&mut Row| ["locks", "ideas"].contains(&row.id.as_str());
        rows.iter_mut()
            .filter(greyed)
            .for_each(|row| row.greyed = true);
        screen.shell.put("home", &rows);
        screen.refresh();
        for id in ["row home locks", "row home ideas"] {
            assert_eq!(screen.element(id).states, [PartState::Disabled], "{id}");
        }
        assert_eq!(screen.element("row home crowbar").states, []);
    }

    const LARGEST: f32 = 53.0 / 17.0;
    #[gpui::test]
    fn a_long_word_is_not_broken_while_the_row_has_room_for_it(cx: &mut TestAppContext) {
        let mut screen = sized(cx, LARGEST);
        let mut rows = home();
        let repo = rows.iter_mut().find(|row| row.id.as_str() == "crowbar");
        let repo = repo.expect("the repository");
        (repo.label, repo.view) = ("lighthouse".to_owned(), Some("board".to_owned()));
        screen.shell.put("home", &rows);
        screen.refresh();
        assert_eq!(lines_of(&mut screen, "name crowbar", (22.0, LARGEST)), 1.0);
        let row = screen.element("row home crowbar").frame;
        let name = screen.cx.debug_bounds("name crowbar").expect("the name");
        let inside = screen.element("inside crowbar").frame;
        assert!(inside.top() >= name.bottom(), "{inside:?} under {name:?}");
        assert!(inside.bottom() <= row.bottom(), "{inside:?} in {row:?}");
        assert!(inside.size.height >= px(super::FINGER), "{inside:?}");
    }

    const LARGE: f32 = 23.0 / 17.0;
    const LONG: &str = "Open the gate of the old lighthouse";

    fn sized(
        cx: &mut TestAppContext,
        scale: f32,
    ) -> Screen<'_> {
        let mut screen = Screen::at_home(cx);
        let mut rows = home();
        let locks = rows.iter_mut().find(|row| row.id.as_str() == "locks");
        let locks = locks.expect("the thread");
        (locks.label, locks.pending_move) = (LONG.to_owned(), Some("feature".to_owned()));
        screen.shell.put("home", &rows);
        screen
            .cx
            .update(|window, _| window.set_rem_size(px(16.0 * scale)));
        screen.refresh();
        screen
    }

    fn lines_of(
        screen: &mut Screen<'_>,
        selector: &'static str,
        (line, scale): (f32, f32),
    ) -> f32 {
        let bounds = screen.cx.debug_bounds(selector).expect("a line of the row");
        let lines = f32::from(bounds.size.height) / (line * scale);
        lines.round()
    }

    #[gpui::test]
    fn at_an_accessibility_size_a_row_is_as_high_as_its_lines(cx: &mut TestAppContext) {
        let mut screen = sized(cx, LARGEST);
        let tall = gpui::size(px(402.0), px(2000.0));
        screen.cx.simulate_resize(tall);
        let row = screen.element("row home locks").frame;
        let name = screen.cx.debug_bounds("name locks").expect("the name");
        let detail = screen.cx.debug_bounds("detail locks").expect("the detail");
        assert_eq!(lines_of(&mut screen, "name locks", (22.0, LARGEST)), 4.0);
        assert_eq!(lines_of(&mut screen, "detail locks", (18.0, LARGEST)), 4.0);
        assert!(name.top() >= row.top(), "{name:?} in {row:?}");
        assert!(detail.bottom() <= row.bottom(), "{detail:?} in {row:?}");
    }

    #[gpui::test]
    fn below_the_accessibility_sizes_a_row_keeps_its_one_line(cx: &mut TestAppContext) {
        for scale in [1.0, LARGE] {
            let mut screen = sized(cx, scale);
            let row = screen.element("row home locks").frame.size.height;
            assert!(
                (f32::from(row) - 50.0 * scale).abs() < 0.5,
                "{scale}: {row:?}"
            );
            assert_eq!(lines_of(&mut screen, "name locks", (22.0, scale)), 1.0);
            assert_eq!(lines_of(&mut screen, "detail locks", (18.0, scale)), 1.0);
        }
    }

    #[test]
    fn the_icon_of_a_branch_is_drawn_in_lines() {
        let cases = [
            ("lock-fill", Some(IconName::Lock)),
            ("git-branch", Some(IconName::GitFork)),
            ("nothing", None),
        ];
        for (icon, wanted) in cases {
            assert_eq!(super::outlined(icon), wanted, "{icon}");
        }
    }
}
