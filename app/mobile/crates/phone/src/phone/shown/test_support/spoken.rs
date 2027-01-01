use std::cell::RefCell;

use platform::KeyboardKind;
use sheet::Request;
use ui::Appearance;

use crate::phone::swift::voice::Voice;

#[derive(Debug, Default)]
pub(crate) struct Spoken(
    RefCell<Vec<Request>>,
    RefCell<Vec<Appearance>>,
    RefCell<Vec<KeyboardKind>>,
);

impl Voice for Spoken {
    fn say(
        &self,
        request: &Request,
    ) {
        self.0.borrow_mut().push(request.clone());
    }

    fn put_the_bar_on(
        &self,
        ground: Appearance,
    ) {
        self.1.borrow_mut().push(ground);
    }

    fn choose_keyboard(
        &self,
        kind: KeyboardKind,
    ) {
        self.2.borrow_mut().push(kind);
    }
}

impl Spoken {
    pub(crate) fn last<Found>(
        &self,
        find: impl Fn(&Request) -> Option<Found>,
    ) -> Option<Found> {
        self.0.borrow().iter().rev().find_map(find)
    }

    pub(crate) fn all<Found>(
        &self,
        find: impl Fn(&Request) -> Option<Found>,
    ) -> Vec<Found> {
        self.0.borrow().iter().filter_map(find).collect()
    }

    pub(crate) fn grounds(&self) -> Vec<Appearance> {
        self.1.borrow().clone()
    }

    pub(crate) fn keyboards(&self) -> Vec<KeyboardKind> {
        self.2.borrow().clone()
    }

    pub(crate) fn times(
        &self,
        is_meant: impl Fn(&Request) -> bool,
    ) -> usize {
        self.0.borrow().iter().filter(|said| is_meant(said)).count()
    }

    pub(crate) fn count(&self) -> usize {
        self.0.borrow().len()
    }

    pub(crate) fn problem(&self) -> Option<(String, String)> {
        self.last(|said| match said {
            Request::Alert(alert) => Some((alert.title.clone(), alert.message.clone()?)),
            _ => None,
        })
    }
}
