use crate::extensions::declaration::views::settings_page::record_view::RecordView;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Keychain {
    Needed,
    Unneeded,
}

impl Keychain {
    pub(crate) fn of(record: &RecordView) -> Self {
        if record.needs_keychain {
            return Self::Needed;
        }
        Self::Unneeded
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn said(field: &str) -> Keychain {
        let text = format!(r#"{{"id":"dw","desired":"enabled","state":"off"{field}}}"#);
        let record: RecordView = serde_json::from_str(&text).unwrap();
        Keychain::of(&record)
    }

    #[test]
    fn a_record_needs_a_keychain_only_when_the_daemon_says_so() {
        let fields = [r#","needsKeychain":true"#, r#","needsKeychain":false"#, ""];
        let found = fields.map(said);
        let wanted = [Keychain::Needed, Keychain::Unneeded, Keychain::Unneeded];
        assert_eq!(found, wanted);
    }
}
