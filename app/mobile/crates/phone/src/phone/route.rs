pub mod adapters;
pub mod keeper;
pub mod place;
mod saved;
mod steps;

use serde::{Deserialize, Serialize};
use stage::Page;

use crate::phone::route::place::Place;

#[derive(Debug, Clone, PartialEq, Eq, Default, Serialize, Deserialize)]
#[serde(default)]
pub struct Route {
    place: Place,
    host: Option<String>,
    space: Option<String>,
    folders: Vec<String>,
    level: u16,
    thread: Option<String>,
    tab: Option<String>,
}

impl Route {
    #[must_use]
    pub fn page(&self) -> Page {
        if self.thread.is_none() {
            return Page::Threads;
        }
        self.place.into()
    }

    #[must_use]
    pub fn level(&self) -> u16 {
        self.level
    }

    #[must_use]
    pub fn host(&self) -> Option<&str> {
        self.host.as_deref()
    }

    #[must_use]
    pub fn space(&self) -> Option<&str> {
        self.space.as_deref()
    }

    #[must_use]
    pub fn folder(&self) -> Option<&str> {
        let above = usize::from(self.level).checked_sub(1)?;
        self.folders.get(above).map(String::as_str)
    }

    #[must_use]
    pub fn thread(&self) -> Option<&str> {
        self.thread.as_deref()
    }

    #[must_use]
    pub fn tab(&self) -> Option<&str> {
        self.tab.as_deref()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn without_a_thread_there_is_only_the_list() {
        for page in Page::ALL {
            let mut route = Route::default();
            route.stand_at(page, 0);
            assert_eq!(route.page(), Page::Threads, "{page:?}");
            route.open_thread("t1");
            route.stand_at(page, 0);
            assert_eq!(route.page(), page);
        }
    }
}
