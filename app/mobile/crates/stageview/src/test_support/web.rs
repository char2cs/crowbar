use std::cell::RefCell;
use std::rc::Rc;

use gpui::{App, AppContext as _, Bounds, Corners, Pixels};
use webview::{CardSide, KeyboardMotion, Touches};

use crate::page::body::Body;
use crate::page::filling::Filling;
use crate::test_support::opened::named;
use crate::test_support::said::Said;
use crate::web::web_frame::WebFrame;
use crate::web::web_page::WebPage;
use crate::web::web_place::WebPlace;

#[derive(Default)]
pub(crate) struct Web(RefCell<Vec<Said>>);

pub(crate) fn web() -> Rc<Web> {
    Rc::default()
}

impl WebFrame for Web {
    fn place(
        &self,
        place: WebPlace,
        _: &mut App,
    ) {
        self.0.borrow_mut().push(Said::Place(place));
    }

    fn place_with_keyboard(
        &self,
        place: WebPlace,
        _: KeyboardMotion,
        _: &mut App,
    ) {
        self.0.borrow_mut().push(Said::Rise(place));
    }

    fn darken(
        &self,
        shade: f32,
        _: &mut App,
    ) {
        self.0.borrow_mut().push(Said::Darken(shade));
    }

    fn lie_under_a_card(
        &self,
        side: Option<CardSide>,
        _: &mut App,
    ) {
        self.0.borrow_mut().push(Said::UnderACard(side));
    }

    fn round(
        &self,
        corners: Corners<Pixels>,
        _: &mut App,
    ) {
        self.0.borrow_mut().push(Said::Round(corners));
    }

    fn set_touches(
        &self,
        touches: Touches,
        _: &mut App,
    ) {
        self.0.borrow_mut().push(Said::Touches(touches));
    }

    fn hide(
        &self,
        _: &mut App,
    ) {
        self.0.borrow_mut().push(Said::Hide);
    }
}

impl Web {
    pub(crate) fn filling(
        self: &Rc<Self>,
        cx: &mut App,
    ) -> Filling {
        let frame = Rc::clone(self);
        let page = cx.new(|_| WebPage::new(frame));
        Filling {
            body: Body::Web(page),
            ..named("A thread")
        }
    }

    pub(crate) fn said(&self) -> Vec<Said> {
        self.0.borrow().clone()
    }

    pub(crate) fn places(&self) -> Vec<WebPlace> {
        self.all(|said| match said {
            Said::Place(place) | Said::Rise(place) => Some(place),
            _ => None,
        })
    }

    pub(crate) fn risen(&self) -> Option<Bounds<Pixels>> {
        match self.said().pop() {
            Some(Said::Rise(place)) => Some(place.page),
            _ => None,
        }
    }

    pub(crate) fn is_shown(&self) -> bool {
        let shown = self.all(|said| match said {
            Said::Place(..) | Said::Rise(..) => Some(true),
            Said::Hide => Some(false),
            _ => None,
        });
        shown.last().copied().unwrap_or_default()
    }

    pub(crate) fn touches(&self) -> Vec<Touches> {
        self.all(|said| match said {
            Said::Touches(touches) => Some(touches),
            _ => None,
        })
    }

    pub(crate) fn corners(&self) -> Vec<Corners<Pixels>> {
        self.all(|said| match said {
            Said::Round(corners) => Some(corners),
            _ => None,
        })
    }

    pub(crate) fn cards(&self) -> Vec<Option<CardSide>> {
        self.all(|said| match said {
            Said::UnderACard(side) => Some(side),
            _ => None,
        })
    }

    pub(crate) fn shades(&self) -> Vec<f32> {
        self.all(|said| match said {
            Said::Darken(shade) => Some(shade),
            _ => None,
        })
    }

    fn all<T>(
        &self,
        of: fn(Said) -> Option<T>,
    ) -> Vec<T> {
        self.said().into_iter().filter_map(of).collect()
    }
}
