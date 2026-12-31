use std::fmt;

use journal::Level;

use crate::error::Error;

pub(crate) enum RemoteEvent<'a> {
    ExchangeFailed { error: &'a Error },
    AddressKept,
    AddressNotKept { error: &'a Error },
}

impl fmt::Display for RemoteEvent<'_> {
    fn fmt(
        &self,
        f: &mut fmt::Formatter<'_>,
    ) -> fmt::Result {
        match self {
            Self::ExchangeFailed { error } => write!(f, "remote exchange failed: {error}"),
            Self::AddressKept => {
                write!(
                    f,
                    "the first address is dead: the one that answered is first now"
                )
            },
            Self::AddressNotKept { error } => {
                write!(f, "the address that answered was not kept: {error}")
            },
        }
    }
}

impl journal::Event for RemoteEvent<'_> {
    fn source(&self) -> &'static str {
        "transport::transport::remote"
    }

    fn name(&self) -> &'static str {
        match self {
            Self::ExchangeFailed { .. } => "remote_exchange_failed",
            Self::AddressKept => "remote_address_kept",
            Self::AddressNotKept { .. } => "remote_address_not_kept",
        }
    }

    fn level(&self) -> Level {
        match self {
            Self::ExchangeFailed { .. } | Self::AddressKept => Level::Debug,
            Self::AddressNotKept { .. } => Level::Warn,
        }
    }
}

#[cfg(test)]
mod tests {
    use journal::Event;

    use super::*;

    #[test]
    fn each_event_has_its_name_level_and_message() {
        let too_large = Error::TooLarge;
        let cases = [
            (
                RemoteEvent::ExchangeFailed { error: &too_large },
                "remote_exchange_failed",
                Level::Debug,
                "remote exchange failed: response too large",
            ),
            (
                RemoteEvent::AddressKept,
                "remote_address_kept",
                Level::Debug,
                "the first address is dead: the one that answered is first now",
            ),
            (
                RemoteEvent::AddressNotKept { error: &too_large },
                "remote_address_not_kept",
                Level::Warn,
                "the address that answered was not kept: response too large",
            ),
        ];
        for (event, name, level, message) in cases {
            assert_eq!(event.name(), name);
            assert_eq!(event.level(), level);
            assert_eq!(event.to_string(), message);
        }
    }
}
