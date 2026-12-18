use crate::error::Result;
use crate::hosted_page::view::Id;
use crate::hosted_page::view::Snapshot;

pub(crate) type Captured = Box<dyn FnOnce(Option<Snapshot>) + Send>;
pub(crate) type Revealed = Box<dyn FnOnce() + Send>;

pub trait ViewCapture {
    fn capture(
        &self,
        id: Id,
        done: Captured,
    ) -> Result<()>;

    fn reveal(
        &self,
        id: Id,
        done: Revealed,
    ) -> Result<()>;
}
