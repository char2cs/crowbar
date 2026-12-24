use crate::error::Result;
use crate::hosted_page::view::Id;

pub trait ViewWindow {
    fn move_window(
        &self,
        id: Id,
    ) -> Result<()>;
}
