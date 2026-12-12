use settings::{EXTENSION_RECORDS, Record, RecordBackend, Records};

const PAGE_PREFIX: &str = "extension-";
const ENABLED: &str = "enabled";
const REVIEW: &str = "review";

pub(crate) fn page_of(extension: &str) -> String {
    format!("{PAGE_PREFIX}{extension}")
}

pub(crate) fn extension_of(page: &str) -> Option<&str> {
    page.strip_prefix(PAGE_PREFIX)
}

pub(crate) fn awaiting_review(
    records: &dyn RecordBackend,
    extension: &str,
) -> bool {
    listed(records, extension).is_some_and(|record| {
        record
            .offered_action()
            .is_some_and(|action| action.id() == REVIEW)
    })
}

pub(crate) fn is_on(
    records: &dyn RecordBackend,
    extension: &str,
) -> bool {
    listed(records, extension).is_some_and(|record| {
        record
            .flags()
            .iter()
            .any(|flag| flag.id() == ENABLED && flag.is_on())
    })
}

fn listed(
    records: &dyn RecordBackend,
    extension: &str,
) -> Option<Record> {
    let Records::Ready(all) = records.records(EXTENSION_RECORDS) else {
        return None;
    };
    all.into_iter().find(|record| record.id() == extension)
}

#[cfg(test)]
mod tests {
    use settings::{FakeBackend, RecordAction, RecordFlag, Snapshot, Values};

    use super::*;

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
            assert_eq!(is_on(&backend, id), on, "{id} on");
            assert_eq!(awaiting_review(&backend, id), review, "{id} review");
        }
    }

    #[test]
    fn an_unready_list_tells_nothing() {
        let loading = FakeBackend::new(Snapshot::new(Values::default()))
            .with_records(EXTENSION_RECORDS, Records::Loading);
        assert!(!is_on(&loading, "git"));
        assert!(!awaiting_review(&loading, "git"));
    }

    #[test]
    fn page_ids_and_extension_ids_round_trip() {
        assert_eq!(page_of("git"), "extension-git");
        assert_eq!(extension_of("extension-git"), Some("git"));
        assert_eq!(extension_of("extensions"), None);
    }
}
