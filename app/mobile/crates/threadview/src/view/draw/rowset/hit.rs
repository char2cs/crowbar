use std::ops::Range;
use std::rc::Rc;
use std::time::Instant;

use gpui::{
    AnyElement, App, ClickEvent, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, WeakEntity, Window, div, px,
};
use sidebar::{HostId, Project, ProjectId, RemovalTray, Row, RowId};

use crate::look::Look;
use crate::look::face::seat::Seat;
use crate::look::face::{Face, GLYPH, NAME, NAME_LINE};
use crate::look::sight::Sight;
use crate::look::sights::Sights;
use crate::look::thing::Thing;
use crate::look::tile::tile;
use crate::page::search::finder::LINE;
use crate::page::search::found::Found;
use crate::view::View;
use crate::view::draw::rowset::leaving::{KEEP, Leaving};
use crate::view::draw::rowset::tell;

const EDGE: f32 = 8.0;
const STEP: f32 = 18.0;
const SIDE: f32 = 12.0;
const ROW: f32 = 50.0;
const CORNER: f32 = 15.0;
const FROM: f32 = 13.5;
const FROM_SHARE: f32 = 0.5;

#[derive(Clone)]
pub(crate) struct Hit {
    pub(crate) look: Look,
    pub(crate) sights: Sights,
    pub(crate) view: WeakEntity<View>,
    pub(crate) found: Rc<Vec<Found>>,
    pub(crate) tray: RemovalTray,
    pub(crate) now: Instant,
    pub(crate) width: f32,
}

impl Hit {
    pub(crate) fn pictured(&self) -> Self {
        Self {
            sights: Sights::pictured(),
            ..self.clone()
        }
    }

    pub(crate) fn built(
        &self,
        range: Range<usize>,
    ) -> Vec<AnyElement> {
        let shown = self.found.get(range).unwrap_or_default();
        shown.iter().map(|found| self.drawn(found)).collect()
    }

    pub(crate) fn points(
        &self,
        found: &Found,
    ) -> f32 {
        let Found::Thread {
            row, place, indent, ..
        } = found
        else {
            return LINE;
        };
        let face = Face {
            place: place.as_deref(),
            ..Face::of(row)
        };
        face.height(&self.look, self.seat(*indent), LINE)
    }

    fn seat(
        &self,
        indent: u8,
    ) -> Seat {
        let margins = STEP.mul_add(f32::from(indent), 2.0 * EDGE) * self.look.scale;
        let room = self.width - margins - 2.0 * SIDE;
        Seat { room, end: 0.0 }
    }

    pub(crate) fn drawn(
        &self,
        found: &Found,
    ) -> AnyElement {
        let points = self.points(found);
        let drawn = match found {
            Found::Space { project, host } => self.space(project, host.as_deref()),
            Found::Thread {
                host,
                space,
                row,
                place,
                indent,
            } => self.thread((host, space, row), place.as_deref(), (*indent, points)),
        };
        div()
            .h(self.look.points(points))
            .w_full()
            .child(drawn)
            .into_any_element()
    }

    fn space(
        &self,
        project: &Project,
        host: Option<&str>,
    ) -> AnyElement {
        let look = &self.look;
        let from = host.map(|host| {
            div()
                .debug_selector(|| "found-from".into())
                .min_w_0()
                .max_w(gpui::relative(FROM_SHARE))
                .truncate()
                .text_size(Look::size(FROM))
                .text_color(look.quiet())
                .child(host.to_owned())
        });
        let name = div()
            .flex_1()
            .min_w_0()
            .truncate()
            .font_family(look.heading)
            .text_size(Look::size(NAME))
            .line_height(look.points(NAME_LINE))
            .child(project.name.clone());
        let thing = Thing::FoundSpace(project.id.clone());
        let target = (project.host.clone(), project.id.clone(), None);
        let shell = self
            .shell(&thing.id(), 0)
            .on_click(self.opens(target))
            .child(tile(&project.mark, look.picture(GLYPH), look))
            .child(name)
            .children(from);
        let sight = Sight::button(project.name.clone(), thing).valued(host.map(str::to_owned));
        self.sights.note(shell, sight).into_any_element()
    }

    fn thread(
        &self,
        one: (&HostId, &ProjectId, &Row),
        place: Option<&str>,
        (indent, points): (u8, f32),
    ) -> AnyElement {
        let (host, space, row) = one;
        let face = Face {
            place,
            ..Face::of(row)
        };
        let thing = Thing::Found(space.clone(), row.id.clone());
        let shell = self.shell(&thing.id(), indent);
        let shell = shell.h(self.look.points(points - (LINE - ROW)));
        if let Some(left) = self.drain(row) {
            let parts = self.leaving().parts(row, left);
            return shell.overflow_hidden().children(parts).into_any_element();
        }
        let target = (host.clone(), space.clone(), Some(row.id.clone()));
        let shell = shell.on_click(self.opens(target)).children(face.parts(
            &self.look,
            self.seat(indent),
            None,
        ));
        let sight = Sight::button(row.shown_label(), thing).valued(face.words());
        self.sights.note(shell, sight).into_any_element()
    }

    fn opens(
        &self,
        target: (HostId, ProjectId, Option<RowId>),
    ) -> impl Fn(&ClickEvent, &mut Window, &mut App) + 'static {
        let view = self.view.clone();
        move |_, _, cx| {
            let (host, space, row) = &target;
            let place = ((host, space), row.as_ref());
            tell(&view, cx, |view, cx| view.open_found(place, cx));
        }
    }

    fn drain(
        &self,
        row: &Row,
    ) -> Option<f32> {
        let hold = self.tray.get(&row.id)?;
        Some(hold.drain(self.now, RemovalTray::DRAIN))
    }

    fn leaving(&self) -> Leaving<'_> {
        Leaving {
            look: &self.look,
            sights: &self.sights,
            view: &self.view,
            keeps: KEEP,
        }
    }

    fn shell(
        &self,
        id: &str,
        indent: u8,
    ) -> gpui::Stateful<gpui::Div> {
        let look = &self.look;
        let pressed = look.pressed();
        div()
            .id(gpui::SharedString::from(id.to_owned()))
            .relative()
            .flex()
            .items_center()
            .h(look.points(ROW))
            .mr(look.points(EDGE))
            .ml(look.points(STEP.mul_add(f32::from(indent), EDGE)))
            .px(px(SIDE))
            .gap(px(SIDE))
            .rounded(look.points(CORNER))
            .active(move |style| style.bg(pressed))
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use sidebar::Command;

    use super::*;
    use crate::test_support::rows::{home, thread};
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    #[gpui::test]
    fn a_space_of_another_computer_says_so_and_is_opened_there(cx: &mut TestAppContext) {
        let spaces = [("here", "home"), ("box", "work")];
        let spaces = spaces.map(|(host, name)| (project(host, name), home()));
        let mut screen = Screen::open(cx, Shell::new(spaces.to_vec()));
        screen.pull_search();
        assert_eq!(screen.element("found home").value, None);
        assert_eq!(screen.element("found work").value.as_deref(), Some("box"));
        screen.press("found work");
        let sent = screen.shell.sent.borrow().first().cloned();
        assert_eq!(sent, Some(Command::SelectHost(HostId::from("box"))));
        assert_eq!(*screen.shell.shown.borrow(), HostId::from("box"));
    }

    #[gpui::test]
    fn the_name_of_a_computer_stays_within_its_line(cx: &mut TestAppContext) {
        let spaces = [
            ("here", "home"),
            (
                "the computer in the upstairs study behind the kitchen",
                "work",
            ),
        ];
        let spaces = spaces.map(|(host, name)| (project(host, name), Vec::new()));
        let mut screen = Screen::open(cx, Shell::new(spaces.to_vec()));
        screen.pull_search();
        screen
            .cx
            .update(|window, _| window.set_rem_size(px(16.0 * 3.0)));
        screen.refresh();
        let line = screen.element("found work").frame;
        let from = screen.cx.debug_bounds("found-from").expect("the computer");
        assert!(from.right() <= line.right(), "{from:?} {line:?}");
    }

    #[gpui::test]
    fn at_an_accessibility_size_a_found_thread_is_as_high_as_its_lines(cx: &mut TestAppContext) {
        let long = "Open the gate of the old lighthouse by the harbour";
        let rows = vec![thread("gate", 0, long), thread("map", 0, "Open the map")];
        let shell = Shell::new(vec![(project("here", "home"), rows)]);
        let mut screen = Screen::open(cx, shell);
        screen
            .cx
            .update(|window, _| window.set_rem_size(px(16.0 * 53.0 / 17.0)));
        screen.refresh();
        screen.pull_search();
        screen.cx.simulate_input("open");
        screen.draw();
        let found = screen.element("found home gate").frame;
        let name = screen.cx.debug_bounds("name gate").expect("the name");
        let place = screen.cx.debug_bounds("detail gate").expect("the place");
        assert!(name.top() >= found.top(), "{name:?} in {found:?}");
        assert!(place.bottom() <= found.bottom(), "{place:?} in {found:?}");
        let next = screen.element("found home map").frame;
        assert!(next.top() >= found.bottom(), "{next:?} under {found:?}");
    }
}
