use std::io;

use crate::phone::route::keeping::kept::Kept;

pub trait Keeper {
    fn read(
        &self,
        kept: Kept,
    ) -> io::Result<Option<String>>;

    fn write(
        &self,
        kept: Kept,
        text: &str,
    ) -> io::Result<()>;
}
