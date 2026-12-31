use store::EndpointError;
use transport::Error;

const NO_LOCAL_NETWORK: &str =
    "Crowbar may not use the local network. Allow it in iOS Settings, then try again.";
const SILENT: &str = "It may be asleep or on another network. Wake it, then try again.";
const ANOTHER: &str = "Then this address leads to another computer. Check it.";
const NEW_CODE: &str = "It may be mistyped or too old. Get a new one on the computer.";
const CODE_FAILED: &str = "That code didn\u{2019}t work";
const CONNECTIONS_OFF: &str = "Device connections are off on the computer. Turn on Allow device connections in its Settings, then try again.";
const OUTDATED: &str = "Crowbar on the computer is too old. Update it there, then try again.";
const TURNED_AWAY: &str = "The computer turned this device away. Wait a moment, then try again.";
const NOT_KEPT: &str = "This device couldn\u{2019}t keep the computer\u{2019}s key. Try again.";
const NOT_AN_ADDRESS: &str = "That isn\u{2019}t an address. It looks like studio-mac.local.";
const NOT_A_PORT: &str = "A port is a number from 1 to 65535.";

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Trouble {
    NoLocalNetwork,
    Silent,
    AnotherComputer,
    CodeRefused,
    ConnectionsOff,
    Outdated,
    TurnedAway,
    NotKept,
    Mistyped(EndpointError),
}

impl Trouble {
    pub(crate) fn of(error: &Error) -> Self {
        match error {
            Error::LocalNetworkClosed { .. } => Self::NoLocalNetwork,
            Error::IdentityChanged(_) => Self::AnotherComputer,
            Error::CodeRefused => Self::CodeRefused,
            Error::DeviceConnectionsOff => Self::ConnectionsOff,
            Error::HostOutdated => Self::Outdated,
            Error::Refused { .. } | Error::MissingField(_) => Self::TurnedAway,
            Error::NotRecorded { .. } | Error::Store(_) | Error::HostsIo { .. } => Self::NotKept,
            _ => Self::Silent,
        }
    }

    pub(crate) fn reason(self) -> &'static str {
        match self {
            Self::NoLocalNetwork => NO_LOCAL_NETWORK,
            Self::Silent => SILENT,
            Self::AnotherComputer => ANOTHER,
            Self::CodeRefused => NEW_CODE,
            Self::ConnectionsOff => CONNECTIONS_OFF,
            Self::Outdated => OUTDATED,
            Self::TurnedAway => TURNED_AWAY,
            Self::NotKept => NOT_KEPT,
            Self::Mistyped(EndpointError::NotAnAddress) => NOT_AN_ADDRESS,
            Self::Mistyped(EndpointError::NotAPort) => NOT_A_PORT,
        }
    }

    pub(crate) fn title(
        self,
        name: &str,
    ) -> String {
        match self {
            Self::CodeRefused => CODE_FAILED.to_owned(),
            _ => format!("Can\u{2019}t reach {name}"),
        }
    }

    pub(crate) fn sentence(
        self,
        name: &str,
    ) -> String {
        if self.is_said_in_full() {
            return self.reason().to_owned();
        }
        format!("{}. {}", self.title(name), self.reason())
    }

    fn is_said_in_full(self) -> bool {
        matches!(
            self,
            Self::AnotherComputer | Self::ConnectionsOff | Self::Mistyped(_)
        )
    }

    pub(crate) fn is_worth_another_try(self) -> bool {
        !matches!(self, Self::CodeRefused | Self::Mistyped(_))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn cases() -> [(Error, &'static str); 5] {
        let closed = Error::LocalNetworkClosed {
            endpoint: "10.0.0.2:3737".into(),
            source: std::io::ErrorKind::HostUnreachable.into(),
        };
        [
            (
                closed,
                "Can\u{2019}t reach Studio Mac. Crowbar may not use the local network. Allow it in iOS Settings, then try again.",
            ),
            (
                Error::HostUnreachable("no".into()),
                "Can\u{2019}t reach Studio Mac. It may be asleep or on another network. Wake it, then try again.",
            ),
            (
                Error::IdentityChanged("no".into()),
                "Then this address leads to another computer. Check it.",
            ),
            (
                Error::CodeRefused,
                "That code didn\u{2019}t work. It may be mistyped or too old. Get a new one on the computer.",
            ),
            (
                Error::DeviceConnectionsOff,
                "Device connections are off on the computer. Turn on Allow device connections in its Settings, then try again.",
            ),
        ]
    }

    #[test]
    fn each_failure_has_its_own_words() {
        for (error, wanted) in cases() {
            let trouble = Trouble::of(&error);
            assert_eq!(trouble.sentence("Studio Mac"), wanted, "{error}");
        }
    }

    #[test]
    fn only_what_may_go_better_is_tried_again() {
        const CASES: [(Trouble, bool); 4] = [
            (Trouble::NoLocalNetwork, true),
            (Trouble::Silent, true),
            (Trouble::CodeRefused, false),
            (Trouble::Mistyped(EndpointError::NotAPort), false),
        ];
        for (trouble, wanted) in CASES {
            assert_eq!(trouble.is_worth_another_try(), wanted, "{trouble:?}");
        }
    }
}
