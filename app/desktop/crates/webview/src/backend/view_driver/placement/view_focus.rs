use crate::error::Result;
use crate::hosted_page::view::Id;

pub trait ViewFocus {
    fn focus(
        &self,
        id: Id,
    ) -> Result<()>;

    fn focus_parent(
        &self,
        id: Id,
    ) -> Result<()>;
}
