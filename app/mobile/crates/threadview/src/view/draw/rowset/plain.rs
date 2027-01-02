use gpui::{
    AnyElement, InteractiveElement, IntoElement, ParentElement, StatefulInteractiveElement, Styled,
    div, font, px,
};
use sidebar::Intent;
use ui::{Icon, IconName, Skeleton};

use crate::look::Look;
use crate::look::face::label::Label;
use crate::look::face::{GLYPH, NAME, NAME_LINE};
use crate::look::sight::Sight;
use crate::look::thing::Thing;
use crate::view::draw::rowset::{Rowset, tell};
use crate::view::draw::{heading, words};

const BIG: f32 = 40.0;
const BIG_LINE: f32 = 44.0;
const ROUTE: f32 = 12.5;
const ROUTE_LINE: f32 = 18.0;
const ROUTE_TOP: f32 = 2.0;
const NOTE: f32 = 15.0;
const NOTE_LINE: f32 = 20.0;
const SIDE: f32 = 18.0;
const TOP: f32 = 4.0;
const NOTE_TOP: f32 = 8.0;
const SMALLEST_BIG: f32 = 0.5;
const CORNER: f32 = 15.0;
const ROW: f32 = 50.0;
const BAR: (f32, f32) = (180.0, 14.0);

impl Rowset {
    pub(super) fn title(
        &self,
        name: &str,
        route: &str,
    ) -> AnyElement {
        let look = &self.look;
        let room = width_within(self.page.width(), look);
        let title = div()
            .relative()
            .mx(look.points(SIDE))
            .pt(look.points(TOP))
            .child(big(name, look).drawn(look, room))
            .child(
                small(route, look)
                    .drawn(look, room)
                    .mt(look.points(ROUTE_TOP))
                    .text_color(look.quiet()),
            );
        let sight = heading(name, "title".to_owned()).valued(Some(route.to_owned()));
        self.sights.note(title, sight).into_any_element()
    }

    pub(super) fn note(
        &self,
        at: usize,
        text: &str,
    ) -> AnyElement {
        let look = &self.look;
        let note = div()
            .relative()
            .mx(look.points(SIDE))
            .pt(look.points(NOTE_TOP))
            .text_color(look.quiet())
            .text_size(Look::size(NOTE))
            .line_height(look.points(NOTE_LINE))
            .child(text.to_owned());
        let sight = words(text, format!("note {at}"));
        self.sights.note(note, sight).into_any_element()
    }

    pub(super) fn press(
        &self,
        at: usize,
        said: (&'static str, &str, IconName),
        intent: &Intent,
    ) -> AnyElement {
        let (look, (id, label, icon)) = (&self.look, said);
        let (view, intent) = (self.view.clone(), intent.clone());
        let pressed = look.pressed();
        let room = width_of_a_press(self.page.width(), look);
        let row = div()
            .id(id)
            .relative()
            .mx(look.points(NOTE_TOP))
            .h(look.points(self.shell_height(at, ROW)))
            .px(px(TOP + NOTE_TOP))
            .gap(px(TOP + NOTE_TOP))
            .flex()
            .items_center()
            .rounded(look.points(CORNER))
            .active(move |style| style.bg(pressed))
            .on_click(move |_, _, cx| tell(&view, cx, |view, cx| view.perform(intent.clone(), cx)))
            .child(Icon::new(icon).size(look.picture(GLYPH)).color(look.ink()))
            .child(pressed_label(label, look).drawn(look, room).min_w_0());
        let sight = Sight::button(label, Thing::Other(format!("press {id}")));
        self.sights.note(row, sight).into_any_element()
    }

    pub(super) fn loading(
        &self,
        at: usize,
    ) -> AnyElement {
        let look = &self.look;
        let (width, height) = BAR;
        let bar = Skeleton::new(("loading", at), look.points(width), look.points(height));
        div()
            .h(look.points(ROW))
            .mx(look.points(SIDE))
            .flex()
            .items_center()
            .child(bar)
            .into_any_element()
    }
}

fn big<'a>(
    name: &'a str,
    look: &Look,
) -> Label<'a> {
    Label::of(name, font(look.heading), (BIG, BIG_LINE)).least(SMALLEST_BIG)
}

fn small<'a>(
    route: &'a str,
    look: &Look,
) -> Label<'a> {
    Label::of(route, font(look.mono), (ROUTE, ROUTE_LINE))
}

fn pressed_label<'a>(
    label: &'a str,
    look: &Look,
) -> Label<'a> {
    Label::of(label, font(look.text), (NAME, NAME_LINE))
}

fn width_within(
    width: f32,
    look: &Look,
) -> f32 {
    width - 2.0 * SIDE * look.scale
}

fn width_of_a_press(
    width: f32,
    look: &Look,
) -> f32 {
    let apart = TOP + NOTE_TOP;
    let inside = 2.0 * apart + apart + f32::from(look.picture(GLYPH));
    width - 2.0 * NOTE_TOP * look.scale - inside
}

pub(crate) fn more_of_a_title(
    (name, route): (&str, &str),
    width: f32,
    look: &Look,
) -> f32 {
    let room = width_within(width, look);
    big(name, look).more(look, room) + small(route, look).more(look, room)
}

pub(crate) fn more_of_a_press(
    label: &str,
    width: f32,
    look: &Look,
) -> f32 {
    pressed_label(label, look).more(look, width_of_a_press(width, look))
}

pub(crate) fn note_height(
    text: &str,
    width: f32,
    look: &Look,
) -> f32 {
    let lines = look.lines(text, (NOTE, width_within(width, look)));
    NOTE_LINE * lines
}

#[cfg(test)]
mod tests {
    use gpui::{App, TestAppContext, Window, px};

    use sidebar::{HostState, Notice, OperationId, OperationPhase, ScopeSync, SpaceOperation};

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_page_begins_with_its_name_and_where_it_is(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.press("row home crowbar");
        screen.press("row home later");
        let title = screen.element("title");
        assert_eq!(title.label, "Later");
        assert_eq!(title.value.as_deref(), Some("home/crowbar/main"));
        let row = screen.element("row home dark").frame;
        assert_eq!(title.frame.size.height, px(4.0 + 44.0 + 2.0 + 18.0));
        assert_eq!(row.top() - title.frame.bottom(), px(12.0 + 2.0));
    }

    #[gpui::test]
    fn bars_stand_where_rows_will_be_and_are_not_read_out(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.shell.reads(ScopeSync::Pending, &[]);
        screen.refresh();
        let ids: Vec<String> = screen
            .elements()
            .into_iter()
            .map(|one| one.id.into())
            .collect();
        assert_eq!(ids, ["hosts", "space home"]);
    }

    fn failed(reason: &str) -> SpaceOperation {
        let phase = OperationPhase::Failed {
            reason: reason.to_owned(),
        };
        let mut held = SpaceOperation::new(OperationId::from("op"), "Import".to_owned(), phase);
        held.operation.id = Some(OperationId::from("op"));
        held
    }

    fn holds(
        screen: &mut Screen<'_>,
        held: &SpaceOperation,
    ) {
        for (_, tree) in screen.shell.spaces.borrow_mut().iter_mut() {
            tree.operation = Some(held.clone());
            tree.notice = Some(Notice::Project);
        }
        screen.refresh();
    }

    #[gpui::test]
    fn a_long_error_ends_above_what_follows_it(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        holds(&mut screen, &failed(&"it is not a repository ".repeat(8)));
        screen.cx.simulate_resize(gpui::size(px(402.0), px(1200.0)));
        for scale in [1.0, 2.0] {
            let size = |window: &mut Window, _: &mut App| window.set_rem_size(px(16.0 * scale));
            screen.cx.update(size);
            screen.refresh();
            let note = screen.element("note 2").frame;
            let next = screen.element("press retry").frame.top();
            assert!(note.bottom() <= next, "{note:?} {next}");
        }
    }

    #[gpui::test]
    fn each_thing_one_can_press_has_a_name_of_its_own(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        screen.shell.is(HostState::NotAvailable);
        holds(&mut screen, &failed("no"));
        let pressed = screen.ids("press");
        let mut names = pressed.clone();
        names.sort();
        names.dedup();
        assert_eq!(names.len(), pressed.len(), "{pressed:?}");
        assert!(names.len() > 3);
    }
}
