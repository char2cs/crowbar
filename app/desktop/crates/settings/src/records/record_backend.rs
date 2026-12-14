use crate::records::Records;
use crate::records::record_command::RecordCommand;
use crate::records::review::Review;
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
