use crate::error::Result;
use crate::view::Id;

pub trait ViewWindow {
    fn move_window(
        &self,
        id: Id,
    ) -> Result<()>;
}
