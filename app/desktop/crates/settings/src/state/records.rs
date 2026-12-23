#[cfg(feature = "fake")]
mod fake_backend;
mod look;
mod record;
mod record_backend;
mod review;

#[cfg(feature = "fake")]
pub use fake_backend::FakeBackend;
pub use look::{FlagLook, Tone};
pub use record::{Line, Record, RecordAction, RecordCommand, RecordFlag};
pub use record_backend::RecordBackend;
pub use review::{Review, ReviewAsk, ReviewPurpose, ReviewTool};

#[derive(Debug, Clone, PartialEq)]
pub enum Records {
    Loading,
    Failed,
    Ready(Vec<Record>),
}
