mod shell;
mod space;

use std::ops::Range;
use std::rc::Rc;
use std::time::Instant;

use gpui::{
    AnyElement, IntoElement, ParentElement, StatefulInteractiveElement, Styled, WeakEntity, div,
};
use sidebar::{HostId, ProjectId, RemovalTray, Row};

use crate::look::Look;
use crate::look::face::Face;
use crate::look::face::fit::seat::Seat;
use crate::look::sight::Sight;
use crate::look::sights::Sights;
use crate::look::thing::Thing;
use crate::page::search::finder::LINE;
use crate::page::search::found::Found;
use crate::view::View;
use crate::view::draw::rowset::leaving::{Leaving, more_of_a_gone_row};

const EDGE: f32 = 8.0;
const STEP: f32 = 18.0;
const SIDE: f32 = 12.0;
const ROW: f32 = 50.0;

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
        let (row, place, indent) = match found {
            Found::Space { project, host } => {
                return self.points_of_a_space(project, host.as_deref());
            },
            Found::Thread {
                row, place, indent, ..
            } => (row, place.as_deref(), *indent),
        };
        let seat = self.seat(indent);
        if self.drain(row).is_some() {
            return LINE + more_of_a_gone_row(row, seat.room, &self.look);
        }
        let face = Face {
            place,
            ..Face::of(row)
        };
        face.height(&self.look, seat, LINE)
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
            Found::Space { project, host } => self.space(project, host.as_deref(), points),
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
            let parts = self.leaving().parts(row, (left, self.seat(indent).room));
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
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use crate::test_support::rows::thread;
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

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
