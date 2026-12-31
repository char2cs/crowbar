pub mod adapters;
pub mod keeping;
pub mod place;
pub mod row_kind;
mod steps;
mod stop;
pub mod thread;

use std::collections::BTreeMap;

use serde::{Deserialize, Serialize};
use stage::Page;

use crate::phone::route::row_kind::RowKind;
use crate::phone::route::stop::Stop;
use crate::phone::route::thread::Thread;

#[derive(Debug, Clone, PartialEq, Eq, Default, Serialize, Deserialize)]
#[serde(default)]
pub struct Route {
    host: Option<String>,
    stop: Stop,
    elsewhere: BTreeMap<String, Stop>,
}

impl Route {
    #[must_use]
    pub fn host(&self) -> Option<&str> {
        self.host.as_deref()
    }

    #[must_use]
    pub fn page(&self) -> Page {
        if self.stop.thread.is_none() {
            return Page::Threads;
        }
        self.stop.place.into()
    }

    #[must_use]
    pub fn level(&self) -> u16 {
        self.stop.level
    }

    #[must_use]
    pub fn path(&self) -> Option<(&str, &[String])> {
        let space = self.stop.space.as_deref()?;
        Some((space, &self.stop.path))
    }

    #[must_use]
    pub fn thread(&self) -> Option<&Thread> {
        self.stop.thread.as_ref()
    }

    #[must_use]
    pub fn read_thread(&self) -> Option<&str> {
        let thread = self.thread().filter(|row| row.kind == RowKind::Thread);
        thread.map(|thread| thread.id.as_str())
    }

    #[must_use]
    pub fn thread_id(&self) -> Option<&str> {
        self.thread().map(|thread| thread.id.as_str())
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
            route.open_thread(("home", "t1"));
            route.stand_at(page, 0);
            assert_eq!(route.page(), page);
        }
    }
}
