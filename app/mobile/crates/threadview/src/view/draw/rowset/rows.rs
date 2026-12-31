use gpui::{
    AnyElement, Div, InteractiveElement, IntoElement, ParentElement, Stateful,
    StatefulInteractiveElement, Styled, div, prelude::FluentBuilder as _, px,
};
use sidebar::{DropMode, Row};
use slotview::Badges;
use ui::{Icon, IconName, PartState};

use crate::look::Look;
use crate::look::face::Face;
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::page::tally::Tally;
use crate::view::draw::rowset::leaving::{KEEP, Leaving};
use crate::view::draw::rowset::{Rowset, tell};

const ROW: f32 = 50.0;
const PLACE: f32 = 54.0;
const HEAD: f32 = 40.0;
const FINGER: f32 = 44.0;
const SIDE: f32 = 8.0;
const STEP: f32 = 18.0;
const GAP: f32 = 12.0;
const CORNER: f32 = 15.0;
const COUNT: f32 = 15.0;
const SMALL: f32 = 14.0;
const ICON: f32 = 16.0;
const LIFTED: f32 = 0.35;
const LINE: f32 = 3.0;
const BETWEEN: f32 = -3.5;
const BAR: f32 = 2.0;

impl Rowset {
    pub(super) fn heading(
        &self,
        row: &Row,
    ) -> AnyElement {
        let look = &self.look;
        let lead = Badges::new(&row.badges).lead();
        let named = lead.and_then(|badge| IconName::named(badge.icon.as_deref()?));
        let icon = Icon::new(named.unwrap_or(IconName::GitFork))
            .size(look.points(ICON))
            .color(look.quiet());
        let head = self
            .shell(row, 0, HEAD)
            .mt(look.points(SIDE))
            .child(icon)
            .child(
                div()
                    .truncate()
                    .font_family(look.mono)
                    .text_size(Look::size(SMALL))
                    .child(row.shown_label().to_owned()),
            );
        let sight = Sight::new(row.shown_label(), ui::PartRole::Heading, self.thing(row));
        self.sights.note(head, sight).into_any_element()
    }

    pub(super) fn thread(
        &self,
        row: &Row,
        indent: u8,
    ) -> AnyElement {
        let face = Face::of(row);
        let shell = self.pressable(row, indent, ROW);
        let shell = shell.children(face.parts(&self.look));
        let sight = Sight::button(row.shown_label(), self.thing(row))
            .valued(face.words())
            .in_state(self.selection(&row.id))
            .in_state(unavailable(row));
        self.sights.note(shell, sight).into_any_element()
    }

    pub(super) fn folder(
        &self,
        row: &Row,
        indent: u8,
        tally: Tally,
    ) -> AnyElement {
        let look = &self.look;
        let face = Face {
            activity: tally.activity,
            attention: tally.attention,
            ..Face::of(row)
        };
        let count = (tally.threads > 0).then(|| tally.threads.to_string());
        let end = div()
            .flex()
            .flex_none()
            .items_center()
            .gap(look.points(GAP))
            .text_size(Look::size(COUNT))
            .text_color(look.quiet())
            .children(count.clone())
            .child(
                Icon::new(IconName::CaretRight)
                    .size(look.points(SMALL))
                    .color(look.quiet()),
            );
        let end = match (&row.view, tally.threads) {
            (None, _) | (_, 0) => end.into_any_element(),
            _ => self.inside(row, end),
        };
        let shell = self
            .pressable(row, indent, PLACE)
            .children(face.parts(look))
            .child(end);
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
    ) -> AnyElement {
        let marks = self.marks.as_ref();
        let left = marks.map_or(0.0, |marks| marks.drain(&row.id));
        let leaving = Leaving {
            look: &self.look,
            sights: &self.sights,
            view: &self.view,
            keeps: KEEP,
        };
        self.shell(row, indent, ROW)
            .overflow_hidden()
            .children(leaving.parts(row, left))
            .into_any_element()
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
            .min_w(self.look.points(FINGER))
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
        let is_lifted = marks.is_some_and(|marks| marks.lifted.as_ref() == Some(&row.id));
        let hint = marks.and_then(|marks| marks.hint.as_ref());
        let landing = hint.filter(|hint| hint.row == row.id).map(|hint| hint.mode);
        let line = div()
            .absolute()
            .left_0()
            .right_0()
            .h(px(LINE))
            .rounded(px(LINE))
            .bg(look.palette.sidebar_drop_line());
        let shell = div()
            .id(gpui::SharedString::from(row.id.as_str().to_owned()))
            .relative()
            .flex()
            .items_center()
            .h(look.points(height))
            .my(look.points(BAR))
            .mr(look.points(SIDE))
            .ml(look.points(STEP.mul_add(f32::from(indent), SIDE)))
            .px(look.points(GAP))
            .gap(look.points(GAP))
            .rounded(look.points(CORNER))
            .when(wash > 0.0, |shell| shell.bg(look.marked(wash)))
            .when(is_lifted || row.greyed, |shell| shell.opacity(LIFTED));
        match landing {
            Some(DropMode::Before) => shell.child(line.top(px(BETWEEN))),
            Some(DropMode::After) => shell.child(line.bottom(px(BETWEEN))),
            Some(DropMode::Into) => shell.bg(look.palette.sidebar_drop_nest()),
            None => shell,
        }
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

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use sidebar::{Attention, Row, RowId};
    use ui::PartState;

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
    fn the_open_thread_is_marked_and_a_branch_is_a_heading(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.shell.current.replace(Some(RowId::from("locks")));
        screen.refresh();
        assert_eq!(
            screen.element("row home locks").states,
            [PartState::Selected]
        );
        assert_eq!(screen.element("row home ideas").states, []);
        screen.press("row home crowbar");
        let role = screen.element("row home main").role;
        assert_eq!(role, ui::PartRole::Heading);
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
}
