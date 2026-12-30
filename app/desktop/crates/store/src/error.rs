use std::path::PathBuf;

#[derive(Debug, thiserror::Error)]
#[non_exhaustive]
pub enum Error {
    #[error(transparent)]
    Daemon(#[from] daemonapi::Error),
    #[error("shell data: stream: {0}")]
    Stream(String),
    #[error(
        "This file's thread was deleted, so there is nowhere to save it. Your text is still open: copy it, or discard it."
    )]
    ThreadGone,
    #[error("This file's thread is not loaded yet. Try again in a moment.")]
    ThreadNotLoaded,
    #[error("shell data: {path}: {source}")]
    File {
        path: PathBuf,
        #[source]
        source: std::io::Error,
    },
    #[error("shell data: settings writer: {0}")]
    Writer(#[source] std::io::Error),
    #[error("shell data: {path} is not valid JSON: {source}")]
    Json {
        path: PathBuf,
        #[source]
        source: serde_json::Error,
    },
}

const CONFLICT: u16 = 409;

impl Error {
    pub(crate) fn is_conflict(&self) -> bool {
        matches!(
            self,
            Self::Daemon(daemonapi::Error::Refused {
                status: CONFLICT,
                ..
            })
        )
    }

    pub(crate) fn reason(&self) -> String {
        match self {
            Self::Daemon(daemonapi::Error::Refused { message, .. }) => message.clone(),
            other => other.to_string(),
        }
    }
}

pub type Result<T> = std::result::Result<T, Error>;

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_refusal_reads_as_the_daemons_words_and_anything_else_as_its_own_text() {
        let refused = Error::Daemon(daemonapi::Error::Refused {
            path: "/v1/x".into(),
            status: 409,
            code: None,
            message: "name taken".into(),
            data: Box::default(),
        });
        let stream = Error::Stream("closed".into());
        assert_eq!(refused.reason(), "name taken");
        assert_eq!(stream.reason(), stream.to_string());
    }
}
