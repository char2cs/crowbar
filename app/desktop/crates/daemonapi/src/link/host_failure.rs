use crate::error::Error;
use crate::request::client::proxy_failure::{
    ANSWER_LOST_CODE, HOST_IDENTITY_CHANGED_CODE, HOST_UNREACHABLE_CODE, UNEXPLAINED_CODE,
    UNKNOWN_HOST_CODE,
};

const UNAUTHORIZED: u16 = 401;
const UPGRADE_REQUIRED: u16 = 426;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum HostFailure {
    Unreachable,
    IdentityChanged,
    Refused,
    NotPaired,
    UpdateRequired,
    Unexplained(u16),
}

impl HostFailure {
    #[must_use]
    pub(crate) fn of(error: &Error) -> Option<Self> {
        let Error::Refused { status, code, .. } = error else {
            return None;
        };
        match code.as_deref() {
            Some(HOST_IDENTITY_CHANGED_CODE) => Some(Self::IdentityChanged),
            Some(HOST_UNREACHABLE_CODE | ANSWER_LOST_CODE) => Some(Self::Unreachable),
            Some(UNKNOWN_HOST_CODE) => Some(Self::NotPaired),
            _ if *status == UNAUTHORIZED => Some(Self::Refused),
            _ if *status == UPGRADE_REQUIRED => Some(Self::UpdateRequired),
            Some(UNEXPLAINED_CODE) => Some(Self::Unexplained(*status)),
            _ => None,
        }
    }
}

impl Error {
    #[must_use]
    pub fn update_required(&self) -> bool {
        HostFailure::of(self) == Some(HostFailure::UpdateRequired)
    }

    #[must_use]
    pub fn answer_lost(&self) -> bool {
        match self {
            Self::Refused { code, .. } => code.as_deref() == Some(ANSWER_LOST_CODE),
            Self::Request { source, .. } => {
                matches!(
                    source,
                    protocol::Error::Interrupted | protocol::Error::Timeout
                )
            },
            _ => false,
        }
    }

    #[must_use]
    pub fn pairing_ended(&self) -> bool {
        matches!(
            HostFailure::of(self),
            Some(HostFailure::Refused | HostFailure::NotPaired)
        )
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn refused(
        status: u16,
        code: Option<&str>,
    ) -> Error {
        Error::Refused {
            path: "/v1/x".into(),
            status,
            code: code.map(str::to_owned),
            message: "words".into(),
            data: Box::default(),
        }
    }

    #[test]
    fn each_host_trouble_is_told_from_its_code_or_status_and_a_daemon_refusal_is_none() {
        let cases = [
            (
                refused(503, Some("host_unreachable")),
                Some(HostFailure::Unreachable),
            ),
            (
                refused(502, Some("host_identity_changed")),
                Some(HostFailure::IdentityChanged),
            ),
            (
                refused(502, Some("unknown_host")),
                Some(HostFailure::NotPaired),
            ),
            (
                refused(401, Some("no_credential")),
                Some(HostFailure::Refused),
            ),
            (refused(401, None), Some(HostFailure::Refused)),
            (
                refused(500, Some("unexplained")),
                Some(HostFailure::Unexplained(500)),
            ),
            (refused(426, None), Some(HostFailure::UpdateRequired)),
            (refused(500, Some("internal")), None),
            (refused(409, Some("conflict")), None),
            (refused(500, None), None),
            (Error::Stream("closed".into()), None),
        ];
        for (error, kind) in cases {
            assert_eq!(HostFailure::of(&error), kind, "{error:?}");
            assert_eq!(
                error.update_required(),
                kind == Some(HostFailure::UpdateRequired)
            );
            let ended = [Some(HostFailure::Refused), Some(HostFailure::NotPaired)];
            assert_eq!(error.pairing_ended(), ended.contains(&kind), "{error:?}");
        }
    }

    fn asked(source: protocol::Error) -> Error {
        Error::Request {
            path: "/v1/x".into(),
            source,
        }
    }

    #[test]
    fn an_answer_is_lost_only_when_the_request_had_gone_out() {
        let lost = refused(502, Some("answer_lost"));
        assert_eq!(HostFailure::of(&lost), Some(HostFailure::Unreachable));
        let cases = [
            (lost, true),
            (asked(protocol::Error::Interrupted), true),
            (asked(protocol::Error::Timeout), true),
            (asked(protocol::Error::NoHostNamed), false),
            (refused(503, Some("host_unreachable")), false),
            (refused(503, Some("daemon_unavailable")), false),
            (refused(500, None), false),
        ];
        for (error, is_lost) in cases {
            assert_eq!(error.answer_lost(), is_lost, "{error:?}");
        }
    }
}
