mod card;
#[cfg(feature = "fake")]
mod fake_backend;
mod permission_sheet;
mod record;
mod record_backend;
mod review;
mod tone;

pub use card::{Card, Fact};
#[cfg(feature = "fake")]
pub use fake_backend::FakeBackend;
pub use permission_sheet::PermissionSheet;
pub use record::{Line, Record, RecordAction, RecordCommand, RecordFlag};
pub use record_backend::RecordBackend;
pub use review::{Review, ReviewAsk, ReviewItem, ReviewPurpose, ReviewSection, ReviewTool};
pub use tone::Tone;

#[derive(Debug, Clone, PartialEq)]
pub enum Records {
    Loading,
    Failed,
    Ready(Vec<Record>),
}
