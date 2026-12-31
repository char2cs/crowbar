use std::cell::RefCell;
use std::collections::BTreeMap;
use std::io;

use crate::phone::route::keeping::keeper::Keeper;
use crate::phone::route::keeping::kept::Kept;

#[derive(Debug, Default)]
pub(crate) struct Shelf(RefCell<BTreeMap<Kept, String>>);

impl Shelf {
    pub(crate) fn holding(
        kept: Kept,
        text: Option<&str>,
    ) -> Self {
        let held = text.map(|text| (kept, text.to_owned()));
        Self(RefCell::new(held.into_iter().collect()))
    }
}

impl Keeper for Shelf {
    fn read(
        &self,
        kept: Kept,
    ) -> io::Result<Option<String>> {
        Ok(self.0.borrow().get(&kept).cloned())
    }

    fn write(
        &self,
        kept: Kept,
        text: &str,
    ) -> io::Result<()> {
        self.0.borrow_mut().insert(kept, text.to_owned());
        Ok(())
    }
}
