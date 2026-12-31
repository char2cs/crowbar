use std::cell::RefCell;

use gpui::App;
use gradient::SpaceTheme;
use protocol::HostId;
use welcome::{Space, Spaces, Threads};

#[derive(Default)]
pub(crate) struct Shelf(RefCell<Option<Vec<Space>>>);

impl Shelf {
    pub(crate) fn has(
        &self,
        names: &[&str],
    ) {
        let spaces = names.iter().map(|name| Space {
            id: name.to_lowercase(),
            name: (*name).to_owned(),
            theme: SpaceTheme::default(),
            threads: Threads::default(),
        });
        *self.0.borrow_mut() = Some(spaces.collect());
    }
}

impl Spaces for Shelf {
    fn arrived_from(
        &self,
        _: &HostId,
        _: &App,
    ) -> Option<Vec<Space>> {
        self.0.borrow().clone()
    }
}
