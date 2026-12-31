use std::fmt;

use journal::Level;

use crate::error::Error;

pub(crate) enum PartingEvent<'a> {
    NotRestored { error: &'a Error },
    NotRevoked { error: &'a Error },
}

impl fmt::Display for PartingEvent<'_> {
    fn fmt(
        &self,
        f: &mut fmt::Formatter<'_>,
    ) -> fmt::Result {
        match self {
            Self::NotRestored { error } => {
                write!(f, "a pairing that was left stays recorded: {error}")
            },
            Self::NotRevoked { error } => {
                write!(f, "a pairing that was left stays on the host: {error}")
            },
        }
    }
}

impl journal::Event for PartingEvent<'_> {
    fn source(&self) -> &'static str {
        "transport::pairing"
    }

    fn name(&self) -> &'static str {
        match self {
            Self::NotRestored { .. } => "parting_not_restored",
            Self::NotRevoked { .. } => "parting_not_revoked",
        }
    }

    fn level(&self) -> Level {
        Level::Warn
    }
}

#[cfg(test)]
mod tests {
    use journal::Event as _;

    use super::*;

    #[test]
    fn each_event_has_its_name_and_message() {
        let error = &Error::NoCredential;
        let cases = [
            (PartingEvent::NotRestored { error }, "parting_not_restored"),
            (PartingEvent::NotRevoked { error }, "parting_not_revoked"),
        ];
        for (event, name) in cases {
            assert_eq!((event.name(), event.level()), (name, Level::Warn));
            assert!(event.to_string().contains(&error.to_string()), "{event}");
        }
    }
}
