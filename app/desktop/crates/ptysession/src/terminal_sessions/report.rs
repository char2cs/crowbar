use crate::error::Error;

const CONFLICT: u16 = 409;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Report {
    Bound(String),
    Gone,
    Failed(String),
    Refused(String),
    StopFailed(String),
}

impl Report {
    pub(crate) fn of(error: &Error) -> Self {
        let conflict = matches!(
            error,
            Error::Api(daemonapi::Error::Refused {
                status: CONFLICT,
                ..
            })
        );
        if conflict {
            return Self::Refused(error.words());
        }
        Self::Failed(error.to_string())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn refused(status: u16) -> Error {
        Error::Api(daemonapi::Error::Refused {
            path: "/v1/x".to_owned(),
            status,
            code: None,
            message: "The directory of this row is gone.".to_owned(),
            data: Box::default(),
        })
    }

    #[test]
    fn a_conflict_is_reported_in_the_daemon_s_words_and_anything_else_as_a_failure() {
        let gone = Report::of(&refused(409));
        let words = "The directory of this row is gone.".to_owned();
        assert_eq!(gone, Report::Refused(words));
        assert!(matches!(Report::of(&refused(500)), Report::Failed(_)));
    }
}
