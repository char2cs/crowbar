use std::cell::RefCell;
use std::rc::Rc;

use gpui::{Bounds, ParentElement, Pixels, Styled as _, canvas};
use sheet::{Element, ElementRole, ElementState, Frame};

#[derive(Debug, Clone, Default)]
pub(crate) struct Sights(Rc<RefCell<Vec<Element>>>);

impl Sights {
    pub(crate) fn clear(&self) {
        self.0.borrow_mut().clear();
    }

    pub(crate) fn told(&self) -> Vec<Element> {
        self.0.borrow().clone()
    }

    pub(crate) fn note<E: ParentElement>(
        &self,
        drawn: E,
        element: Element,
    ) -> E {
        let seen = Rc::clone(&self.0);
        let probe = canvas(
            move |bounds, window, _| {
                let visible = bounds.intersect(&window.content_mask().bounds);
                let frame = frame_of(visible);
                seen.borrow_mut().push(Element { frame, ..element });
            },
            |_, (), _, _| {},
        );
        drawn.child(probe.absolute().inset_0())
    }
}

pub(crate) fn element(
    id: impl Into<String>,
    label: impl Into<String>,
    role: ElementRole,
) -> Element {
    Element {
        id: id.into(),
        frame: frame_of(Bounds::default()),
        label: label.into(),
        role,
        value: None,
        states: Vec::new(),
    }
}

pub(crate) fn disabled(element: Element) -> Element {
    Element {
        states: vec![ElementState::Disabled],
        ..element
    }
}

fn frame_of(bounds: Bounds<Pixels>) -> Frame {
    Frame {
        x: bounds.origin.x.into(),
        y: bounds.origin.y.into(),
        width: bounds.size.width.into(),
        height: bounds.size.height.into(),
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, div, point, px, size};

    use super::*;

    #[gpui::test]
    fn what_was_drawn_tells_its_place(cx: &mut TestAppContext) {
        let cx = cx.add_empty_window();
        let sights = Sights::default();
        let told = disabled(element("go", "Continue", ElementRole::Button));
        let drawn = sights.note(div().relative().w(px(100.0)).h(px(54.0)), told);
        let room = size(px(300.0), px(300.0));
        cx.draw(point(px(20.0), px(30.0)), room, |_, _| drawn);
        let told = sights.told();
        let found = told.first().map(|seen| (seen.frame, seen.states.clone()));
        let wanted = Frame {
            x: 20.0,
            y: 30.0,
            width: 100.0,
            height: 54.0,
        };
        assert_eq!(found, Some((wanted, vec![ElementState::Disabled])));
        sights.clear();
        assert_eq!(sights.told(), []);
    }
}
