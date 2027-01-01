use settings::Key;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Asked {
    Setting(Key),
    Record { source: String, record: String },
}

impl Asked {
    #[must_use]
    pub fn record(
        source: &str,
        record: &str,
    ) -> Self {
        Self::Record {
            source: source.to_owned(),
            record: record.to_owned(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_record_is_known_by_its_list_and_its_own_id() {
        let asked = Asked::record("hosts", "lab");
        assert_eq!(asked, Asked::record("hosts", "lab"));
        assert_ne!(asked, Asked::record("agents", "lab"));
        assert_ne!(asked, Asked::Setting(Key::new("hosts")));
    }
}
