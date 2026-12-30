use crate::schema::CardSource;
use crate::state::records::Card;
use crate::state::records::RecordCommand;
use crate::state::records::Records;
use crate::state::records::Review;
use crate::state::records::ReviewPurpose;
use crate::values::Error;

pub trait RecordBackend {
    fn records(
        &self,
        source: &str,
    ) -> Records;

    fn review(
        &self,
        extension: &str,
        purpose: ReviewPurpose,
    ) -> Option<Review>;

    fn cards(
        &self,
        source: &CardSource,
    ) -> Vec<Card>;

    fn apply(
        &self,
        source: &str,
        record: &str,
        command: RecordCommand,
    ) -> Result<(), Error>;
}
