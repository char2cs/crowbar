use crate::extensions::declaration::views::settings_page::record_view::RecordView;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub enum WaitingUpdate {
    #[default]
    Absent,
    Announced,
    Reviewable {
        refused: Option<String>,
    },
}

impl WaitingUpdate {
    pub(crate) fn of(record: &RecordView) -> Self {
        match &record.staged {
            Some(staged) => Self::Reviewable {
                refused: staged.refused.clone(),
            },
            None if record.staged_version.is_empty() => Self::Absent,
            None => Self::Announced,
        }
    }

    pub(crate) fn is_waiting(&self) -> bool {
        *self != Self::Absent
    }

    pub(crate) fn is_reviewable(&self) -> bool {
        matches!(self, Self::Reviewable { .. })
    }

    pub(crate) fn refusal(&self) -> Option<&str> {
        match self {
            Self::Reviewable { refused } => refused.as_deref(),
            Self::Absent | Self::Announced => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn an_update_is_reviewable_only_once_the_daemon_says_what_it_adds() {
        let cases = [
            ("", WaitingUpdate::Absent),
            (r#","stagedVersion":"2""#, WaitingUpdate::Announced),
            (
                r#","stagedVersion":"2","staged":{}"#,
                WaitingUpdate::Reviewable { refused: None },
            ),
        ];
        for (fields, expected) in cases {
            let text = format!(r#"{{"id":"dw","desired":"enabled","state":"idle"{fields}}}"#);
            let record: RecordView = serde_json::from_str(&text).unwrap();
            assert_eq!(WaitingUpdate::of(&record), expected, "{fields}");
        }
    }
}
