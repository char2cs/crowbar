mod book;
mod host_notes;
mod lost_revoke;
mod note;
mod opening;
mod roster;
mod roster_event;

pub use book::book_error::BookError;
pub use book::host_book::{BookFuture, HostBook};
pub use book::pairing_request::PairingRequest;
pub use host_notes::HostNotes;
pub use note::Note;
pub(crate) use roster::Roster;

use std::sync::Arc;

use crate::extensions::HostExtensionSet;

#[derive(Clone)]
pub struct HostDesk {
    pub book: Arc<dyn HostBook>,
    pub notes: Arc<HostNotes>,
    pub extensions: Arc<HostExtensionSet>,
}

impl std::fmt::Debug for HostDesk {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter.debug_struct("HostDesk").finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{FakeBook, FakeDaemon, notes};

    #[test]
    fn the_desk_debugs_without_its_parts() {
        let desk = HostDesk {
            book: Arc::new(FakeBook::default()),
            notes: Arc::new(notes()),
            extensions: Arc::new(HostExtensionSet::new(FakeDaemon::shared())),
        };
        assert_eq!(format!("{desk:?}"), "HostDesk { .. }");
    }
}
