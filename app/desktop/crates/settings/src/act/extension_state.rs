use crate::schema::catalog::EXTENSION_RECORDS;
use crate::state::records::Record;
use crate::state::records::RecordBackend;
use crate::state::records::Records;

const ENABLED: &str = "enabled";
const REVIEW: &str = "review";

impl dyn RecordBackend + '_ {
    #[must_use]
    pub fn extension(
        &self,
        id: &str,
    ) -> Option<Record> {
        let Records::Ready(all) = self.records(EXTENSION_RECORDS) else {
            return None;
        };
        all.into_iter().find(|record| record.id() == id)
    }

    #[must_use]
    pub fn extension_is_on(
        &self,
        id: &str,
    ) -> bool {
        self.extension(id).is_some_and(|record| {
            record
                .flags()
                .iter()
                .any(|flag| flag.id() == ENABLED && flag.is_on())
        })
    }

    #[must_use]
    pub fn extension_awaits_review(
        &self,
        id: &str,
    ) -> bool {
        self.extension(id).is_some_and(|record| {
            record
                .offered_action()
                .is_some_and(|action| action.id() == REVIEW)
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::state::records::{FakeBackend, Record, RecordAction, RecordFlag, Records};
    use crate::values::{Snapshot, Values};

    fn seen(backend: &FakeBackend) -> &dyn RecordBackend {
        backend
    }

    fn backend() -> FakeBackend {
        let git = Record::new("git", "Git").flag(RecordFlag::new(ENABLED, "On").on());
        let reviewed = Record::new("dw", "Workflows")
            .action(RecordAction::new(REVIEW, "eye", "Review").labelled("Review"));
        let off = Record::new("off", "Off").flag(RecordFlag::new(ENABLED, "On"));
        FakeBackend::new(Snapshot::new(Values::default()))
            .with_records(EXTENSION_RECORDS, Records::Ready(vec![git, reviewed, off]))
    }

    #[test]
    fn the_registry_row_tells_if_an_extension_is_on_or_awaits_review() {
        let backend = backend();
        let cases = [
            ("git", true, false),
            ("dw", false, true),
            ("off", false, false),
            ("missing", false, false),
        ];
        for (id, on, review) in cases {
            assert_eq!(seen(&backend).extension_is_on(id), on, "{id} on");
            assert_eq!(
                seen(&backend).extension_awaits_review(id),
                review,
                "{id} review"
            );
        }
    }

    #[test]
    fn an_unready_list_tells_nothing() {
        let loading = FakeBackend::new(Snapshot::new(Values::default()))
            .with_records(EXTENSION_RECORDS, Records::Loading);
        assert!(!seen(&loading).extension_is_on("git"));
        assert!(!seen(&loading).extension_awaits_review("git"));
    }
}
