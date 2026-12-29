mod card;
mod fact;
#[cfg(feature = "fake")]
mod fake_backend;
mod permission_sheet;
mod record;
mod record_backend;
mod review;

pub use card::Card;
pub use fact::Fact;
#[cfg(feature = "fake")]
pub use fake_backend::FakeBackend;
pub use permission_sheet::PermissionSheet;
pub use record::{Line, Record, RecordAction, RecordCommand, RecordFlag, Tone};
pub use record_backend::RecordBackend;
pub use review::{
    Review, ReviewAdd, ReviewAsk, ReviewItem, ReviewPurpose, ReviewSection, ReviewTool,
};

#[derive(Debug, Clone, PartialEq)]
pub enum Records {
    Loading,
    Failed,
    Ready(Vec<Record>),
}
