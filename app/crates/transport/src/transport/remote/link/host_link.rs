use http::StatusCode;

use crate::error::Error;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum HostLink {
    Connected,
    Reconnecting,
    Unreachable,
    IdentityChanged,
    KeyRefused,
}

impl HostLink {
    pub(crate) fn answering(status: StatusCode) -> Self {
        if status == StatusCode::UNAUTHORIZED {
            return Self::KeyRefused;
        }
        Self::Connected
    }

    pub(crate) fn failing(error: &Error) -> Option<Self> {
        match error {
            Error::UnknownHost(_) => None,
            Error::IdentityChanged(_) => Some(Self::IdentityChanged),
            Error::NoCredential | Error::KeyRefused | Error::BadToken(_) => Some(Self::KeyRefused),
            _ => Some(Self::Unreachable),
        }
    }
}

#[cfg(test)]
mod tests {
    use protocol::HostId;

    use super::*;

    #[test]
    fn a_failure_reads_as_what_a_person_can_do_about_it() {
        let unknown = Error::UnknownHost(HostId::new("host-1").unwrap());
        let cases = [
            (
                Error::IdentityChanged("x".into()),
                Some(HostLink::IdentityChanged),
            ),
            (Error::NoCredential, Some(HostLink::KeyRefused)),
            (
                Error::HostUnreachable("x".into()),
                Some(HostLink::Unreachable),
            ),
            (Error::Body("cut off".into()), Some(HostLink::Unreachable)),
            (unknown, None),
        ];
        for (error, link) in cases {
            assert_eq!(HostLink::failing(&error), link, "{error}");
        }
    }

    const ANSWERS: [(u16, HostLink); 3] = [
        (200, HostLink::Connected),
        (500, HostLink::Connected),
        (401, HostLink::KeyRefused),
    ];

    #[test]
    fn any_answer_is_a_connection_unless_the_key_is_refused() {
        for (status, link) in ANSWERS {
            let status = StatusCode::from_u16(status).unwrap();
            assert_eq!(HostLink::answering(status), link, "{status}");
        }
    }
}
