use crate::error::Result;
use crate::view::Id;
use crate::view::ParentWindow;

pub trait ViewParent {
    fn reparent(
        &self,
        id: Id,
        parent: ParentWindow,
    ) -> Result<()>;
}
