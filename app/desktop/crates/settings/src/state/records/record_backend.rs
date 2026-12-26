use crate::state::records::RecordCommand;
use crate::state::records::Records;
use crate::state::records::Review;
use crate::values::Error;

pub trait RecordBackend {
    fn records(
        &self,
        source: &str,
    ) -> Records;

    fn review(
        &self,
        extension: &str,
    ) -> Option<Review>;

    fn apply(
        &self,
        source: &str,
        record: &str,
        command: RecordCommand,
    ) -> Result<(), Error>;
}
