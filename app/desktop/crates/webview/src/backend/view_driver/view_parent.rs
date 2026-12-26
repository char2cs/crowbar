use crate::error::Result;
use crate::hosted_page::view::Id;
use crate::hosted_page::view::ParentWindow;

pub trait ViewParent {
    fn reparent(
        &self,
        id: Id,
        parent: ParentWindow,
    ) -> Result<()>;
}
