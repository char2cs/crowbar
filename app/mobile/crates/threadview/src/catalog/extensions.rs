use sidebar::{Error, RowId};
use store::extensions::RowOpening;

pub trait Extensions {
    fn row_opening(
        &self,
        action: (&RowId, &str, &str),
    ) -> Result<RowOpening, Error>;

    fn dialog_gone(
        &self,
        dialog: (&str, &str),
    ) -> Option<String>;
}
