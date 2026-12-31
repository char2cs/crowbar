use std::cell::RefCell;

use sheet::Request;

use crate::phone::swift::voice::Voice;

#[derive(Debug, Default)]
pub(crate) struct Spoken(RefCell<Vec<Request>>);

impl Voice for Spoken {
    fn say(
        &self,
        request: &Request,
    ) {
        self.0.borrow_mut().push(request.clone());
    }
}

impl Spoken {
    pub(crate) fn last<Found>(
        &self,
        find: impl Fn(&Request) -> Option<Found>,
    ) -> Option<Found> {
        self.0.borrow().iter().rev().find_map(find)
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
