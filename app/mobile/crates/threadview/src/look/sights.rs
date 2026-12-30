use std::cell::{Ref, RefCell};
use std::rc::Rc;

use gpui::{AnyElement, IntoElement, ParentElement, Pixels, Point, Styled, canvas};
use sheet::Element;

use crate::look::sight::Sight;
use crate::look::thing::Thing;

#[derive(Clone, Default)]
pub(crate) struct Sights(Rc<RefCell<Vec<Sight>>>);

impl Sights {
    pub(crate) fn begin(&self) -> AnyElement {
        let seen = Rc::clone(&self.0);
        canvas(move |_, _, _| seen.borrow_mut().clear(), |_, (), _, _| {})
            .absolute()
            .size_0()
            .into_any_element()
    }

    pub(crate) fn note<E: ParentElement>(
        &self,
        element: E,
        sight: Sight,
    ) -> E {
        let seen = Rc::clone(&self.0);
        let probe = canvas(
            move |bounds, window, _| {
                let visible = bounds.intersect(&window.content_mask().bounds);
                seen.borrow_mut().push(sight.at(bounds, visible));
            },
            |_, (), _, _| {},
        );
        element.child(probe.absolute().inset_0())
    }

    pub(crate) fn built(&self) -> Ref<'_, Vec<Sight>> {
        self.0.borrow()
    }

    pub(crate) fn elements(&self) -> Vec<Element> {
        let seen = self.built();
        let told = seen
            .iter()
            .filter(|sight| sight.is_seen() && sight.thing != Thing::Lot);
        told.map(|sight| sight.element.clone()).collect()
    }

    pub(crate) fn under(
        &self,
        at: Point<Pixels>,
    ) -> Option<Sight> {
        let seen = self.built();
        let holds = |sight: &&Sight| sight.is_under(at) && sight.thing != Thing::Lot;
        seen.iter().rev().find(holds).cloned()
    }

    pub(crate) fn of(
        &self,
        thing: &Thing,
    ) -> Option<Sight> {
        let seen = self.built();
        seen.iter().find(|sight| &sight.thing == thing).cloned()
    }

    pub(crate) fn rows_end(&self) -> Option<Pixels> {
        let seen = self.built();
        let is_row = |sight: &&Sight| matches!(sight.thing, Thing::Row(..));
        let last = seen.iter().rev().find(is_row)?;
        Some(last.bounds.bottom())
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, div, point, px, size};
    use sidebar::{ProjectId, RowId};

    use super::*;

    fn row(id: &str) -> Thing {
        Thing::Row(ProjectId::from("home"), RowId::from(id))
    }

    #[gpui::test]
    fn what_was_drawn_is_found_by_place_and_by_name(cx: &mut TestAppContext) {
        let cx = cx.add_empty_window();
        let sights = Sights::default();
        for _ in 0..2 {
            let one = || div().relative().h(px(50.0)).w_full();
            let drawn = ["a", "b"].map(|id| sights.note(one(), Sight::button(id, row(id))));
            let begin = sights.begin();
            cx.draw(
                point(px(0.0), px(0.0)),
                size(px(100.0), px(200.0)),
                |_, _| div().size_full().child(begin).children(drawn),
            );
        }
        let under = |y: f32| {
            sights
                .under(point(px(10.0), px(y)))
                .map(|sight| sight.thing)
        };
        assert_eq!(under(75.0), Some(row("b")));
        assert_eq!(under(150.0), None);
        assert!(sights.of(&row("a")).is_some() && sights.of(&Thing::Back).is_none());
        assert_eq!(sights.elements().len(), 2);
        assert_eq!(sights.rows_end(), Some(px(100.0)));
    }
}
