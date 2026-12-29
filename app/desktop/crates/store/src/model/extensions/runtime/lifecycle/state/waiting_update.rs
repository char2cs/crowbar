use crate::extensions::declaration::views::settings_page::record_view::RecordView;
use crate::extensions::declaration::views::settings_page::staged_view::StagedView;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub enum WaitingUpdate {
    #[default]
    Absent,
    Announced {
        version: String,
    },
    Reviewable {
        version: String,
        asks: Vec<String>,
        refused: Option<String>,
    },
}

impl WaitingUpdate {
    pub(crate) fn of(record: &RecordView) -> Self {
        let announced = &record.staged_version;
        match &record.staged {
            Some(staged) => Self::reviewable(staged, announced),
            None if announced.is_empty() => Self::Absent,
            None => Self::Announced {
                version: announced.clone(),
            },
        }
    }

    fn reviewable(
        staged: &StagedView,
        announced: &str,
    ) -> Self {
        let version = Some(staged.version.as_str())
            .filter(|version| !version.is_empty())
            .unwrap_or(announced);
        Self::Reviewable {
            version: version.to_owned(),
            asks: staged.grants.clone(),
            refused: staged.refused.clone(),
        }
    }

    pub(crate) fn is_waiting(&self) -> bool {
        *self != Self::Absent
    }

    pub(crate) fn is_reviewable(&self) -> bool {
        matches!(self, Self::Reviewable { .. })
    }

    pub(crate) fn version(&self) -> Option<&str> {
        match self {
            Self::Announced { version } | Self::Reviewable { version, .. } => {
                Some(version.as_str()).filter(|version| !version.is_empty())
            },
            Self::Absent => None,
        }
    }

    pub(crate) fn asks(&self) -> &[String] {
        match self {
            Self::Reviewable { asks, .. } => asks,
            Self::Absent | Self::Announced { .. } => &[],
        }
    }

    pub(crate) fn refusal(&self) -> Option<&str> {
        match self {
            Self::Reviewable { refused, .. } => refused.as_deref(),
            Self::Absent | Self::Announced { .. } => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (
        &'static str,
        bool,
        Option<&'static str>,
        &'static [&'static str],
    );

    #[test]
    fn an_update_is_reviewable_only_once_the_daemon_says_what_it_adds() {
        const CASES: &[Case] = &[
            ("", false, None, &[]),
            (r#","stagedVersion":"2""#, false, Some("2"), &[]),
            (r#","stagedVersion":"2","staged":{}"#, true, Some("2"), &[]),
            (
                r#","stagedVersion":"2","staged":{"version":"3","grants":["mcp"]}"#,
                true,
                Some("3"),
                &["mcp"],
            ),
        ];
        for &(fields, reviewable, version, asks) in CASES {
            let text = format!(r#"{{"id":"dw","desired":"enabled","state":"idle"{fields}}}"#);
            let record: RecordView = serde_json::from_str(&text).unwrap();
            let update = WaitingUpdate::of(&record);
            assert_eq!(update.is_reviewable(), reviewable, "{fields}");
            assert_eq!(update.is_waiting(), version.is_some(), "{fields}");
            assert_eq!(update.version(), version, "{fields}");
            assert_eq!(update.asks(), asks, "{fields}");
        }
    }
}
