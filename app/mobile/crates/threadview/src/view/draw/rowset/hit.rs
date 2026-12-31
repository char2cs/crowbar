use std::rc::Rc;
use std::time::Instant;

use gpui::{
    AnyElement, App, ClickEvent, InteractiveElement, IntoElement, ParentElement,
    StatefulInteractiveElement, Styled, WeakEntity, Window, div,
};
use sidebar::{HostId, Project, ProjectId, RemovalTray, Row, RowId};

use crate::look::Look;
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

pub(crate) struct Hit {
    pub(crate) look: Look,
    pub(crate) sights: Sights,
    pub(crate) view: WeakEntity<View>,
    pub(crate) found: Rc<Vec<Found>>,
    pub(crate) tray: RemovalTray,
    pub(crate) now: Instant,
}

impl Hit {
    pub(crate) fn drawn(
        &self,
        found: &Found,
    ) -> AnyElement {
        let drawn = match found {
            Found::Space { project, host } => self.space(project, host.as_deref()),
            Found::Thread {
                host,
                space,
                row,
                place,
                indent,
            } => self.thread((host, space, row), place.as_deref(), *indent),
        };
        div()
            .h(self.look.points(LINE))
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
            .child(tile(&project.mark, look.points(GLYPH), look))
            .child(name)
            .children(from);
        let sight = Sight::button(project.name.clone(), thing).valued(host.map(str::to_owned));
        self.sights.note(shell, sight).into_any_element()
    }

    fn thread(
        &self,
        one: (&HostId, &ProjectId, &Row),
        place: Option<&str>,
        indent: u8,
    ) -> AnyElement {
        let (host, space, row) = one;
        let face = Face {
            place,
            ..Face::of(row)
        };
        let thing = Thing::Found(space.clone(), row.id.clone());
        let shell = self.shell(&thing.id(), indent);
        if let Some(left) = self.drain(row) {
            let parts = self.leaving().parts(row, left);
            return shell.overflow_hidden().children(parts).into_any_element();
        }
        let target = (host.clone(), space.clone(), Some(row.id.clone()));
        let shell = shell
            .on_click(self.opens(target))
            .children(face.parts(&self.look));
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
            .px(look.points(SIDE))
            .gap(look.points(SIDE))
            .rounded(look.points(CORNER))
            .active(move |style| style.bg(pressed))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use sidebar::Command;

    use super::*;
    use crate::test_support::rows::home;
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
            .update(|window, _| window.set_rem_size(gpui::px(16.0 * 3.0)));
        screen.refresh();
        let line = screen.element("found work").frame;
        let from = screen.cx.debug_bounds("found-from").expect("the computer");
        assert!(from.right() <= line.right(), "{from:?} {line:?}");
    }
}
