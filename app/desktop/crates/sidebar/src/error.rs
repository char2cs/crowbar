use std::path::PathBuf;

#[derive(Debug, thiserror::Error)]
#[non_exhaustive]
pub enum Error {
    #[error("sidebar: command refused: {reason}")]
    Refused { reason: String },
    #[error("sidebar: {title}: {reason}")]
    Failed { title: String, reason: String },
    #[error("sidebar: read preferences {path}: {source}")]
    ReadPreferences {
        path: PathBuf,
        #[source]
        source: std::io::Error,
    },
    #[error("sidebar: write preferences {path}: {source}")]
    WritePreferences {
        path: PathBuf,
        #[source]
        source: std::io::Error,
    },
    #[error("sidebar: parse preferences {path}: {source}")]
    ParsePreferences {
        path: PathBuf,
        #[source]
        source: serde_json::Error,
    },
}

impl Error {
    #[must_use]
    pub fn into_reason(self) -> String {
        match self {
            Self::Refused { reason } => reason,
            other => other.to_string(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_refusal_gives_its_bare_reason_and_the_rest_say_what_failed() {
        let reason = || "busy".to_owned();
        let title = "Move".to_owned();
        let refused = Error::Refused { reason: reason() };
        let failed = Error::Failed {
            title,
            reason: reason(),
        };
        assert_eq!(refused.into_reason(), "busy");
        assert_eq!(failed.into_reason(), "sidebar: Move: busy");
    }
}
