use std::cell::RefCell;

use gpui::App;
use gradient::SpaceTheme;
use protocol::HostId;

use crate::parts::space::Space;
use crate::parts::spaces::Spaces;
use crate::parts::threads::Threads;

#[derive(Default)]
pub(crate) struct Shelf(RefCell<Option<Vec<Space>>>);

impl Shelf {
    pub(crate) fn has(
        &self,
        names: &[&str],
    ) {
        let space = |name: &&str| Space {
            id: (*name).to_owned(),
            name: (*name).to_owned(),
            theme: SpaceTheme::default(),
            threads: Threads::default(),
        };
        *self.0.borrow_mut() = Some(names.iter().map(space).collect());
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
