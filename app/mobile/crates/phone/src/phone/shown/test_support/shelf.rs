use std::cell::RefCell;
use std::io;

use crate::phone::route::keeper::Keeper;

#[derive(Debug, Default)]
pub(crate) struct Shelf(RefCell<Option<String>>);

impl Shelf {
    pub(crate) fn holding(text: Option<&str>) -> Self {
        Self(RefCell::new(text.map(str::to_owned)))
    }
}

impl Keeper for Shelf {
    fn read(&self) -> io::Result<Option<String>> {
        Ok(self.0.borrow().clone())
    }

    fn write(
        &self,
        text: &str,
    ) -> io::Result<()> {
        self.0.replace(Some(text.to_owned()));
        Ok(())
    }
}
