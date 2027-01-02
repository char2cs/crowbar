use protocol::DaemonResponse;

use crate::error::Error;

pub(crate) const DAEMON_UNAVAILABLE_CODE: &str = "daemon_unavailable";
pub(crate) const ANSWER_LOST_CODE: &str = "answer_lost";
pub(crate) const HOST_UNREACHABLE_CODE: &str = "host_unreachable";
pub(crate) const HOST_IDENTITY_CHANGED_CODE: &str = "host_identity_changed";
pub(crate) const NO_CREDENTIAL_CODE: &str = "no_credential";
pub(crate) const KEY_REFUSED_CODE: &str = "key_refused";
pub(crate) const UNKNOWN_HOST_CODE: &str = "unknown_host";
pub(crate) const UNEXPLAINED_CODE: &str = "unexplained";

const UNAUTHORIZED: u16 = 401;
const BAD_GATEWAY: u16 = 502;
const SERVICE_UNAVAILABLE: u16 = 503;

type Failure = (&'static str, u16, &'static str, &'static str);

const FAILURES: [Failure; 7] = [
    (
        protocol::DAEMON_UNAVAILABLE,
        SERVICE_UNAVAILABLE,
        DAEMON_UNAVAILABLE_CODE,
        "the daemon is not running yet",
    ),
    (
        protocol::ANSWER_LOST,
        BAD_GATEWAY,
        ANSWER_LOST_CODE,
        "the connection ended before the answer came",
    ),
    (
        protocol::HOST_UNREACHABLE,
        SERVICE_UNAVAILABLE,
        HOST_UNREACHABLE_CODE,
        "the remote host is unreachable",
    ),
    (
        protocol::HOST_IDENTITY_CHANGED,
        BAD_GATEWAY,
        HOST_IDENTITY_CHANGED_CODE,
        "this host's identity changed \u{2014} its certificate no longer matches what was pinned",
    ),
    (
        protocol::NO_CREDENTIAL,
        UNAUTHORIZED,
        NO_CREDENTIAL_CODE,
        "no stored credential for this host \u{2014} pair it again",
    ),
    (
        protocol::KEY_REFUSED,
        UNAUTHORIZED,
        KEY_REFUSED_CODE,
        "this host no longer accepts the key \u{2014} pair it again",
    ),
    (
        protocol::UNKNOWN_HOST,
        BAD_GATEWAY,
        UNKNOWN_HOST_CODE,
        "unknown remote host",
    ),
];

pub(crate) fn refusal(
    path: &str,
    response: &DaemonResponse,
) -> Option<Error> {
    let (_, code, message) = named(response.proxy_marker()?)?;
    Some(refused(path, response.status(), (code, message)))
}

pub(crate) fn stream_refusal(
    path: &str,
    marker: &str,
) -> Option<Error> {
    let (status, code, message) = named(marker)?;
    Some(refused(path, status, (code, message)))
}

fn named(marker: &str) -> Option<(u16, &'static str, &'static str)> {
    let failure = FAILURES.iter().find(|(named, ..)| *named == marker);
    failure.map(|&(_, status, code, message)| (status, code, message))
}

fn refused(
    path: &str,
    status: u16,
    (code, message): (&str, &str),
) -> Error {
    Error::Refused {
        path: path.to_owned(),
        status,
        code: Some(code.to_owned()),
        message: message.to_owned(),
        data: Box::default(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn marked(marker: &str) -> DaemonResponse {
        let headers = vec![(protocol::PROXY_HEADER.to_owned(), marker.to_owned())];
        DaemonResponse::new(502, headers, b"plain text".to_vec())
    }

    fn code_of(response: &DaemonResponse) -> Option<String> {
        match refusal("/p", response)? {
            Error::Refused { code, .. } => code,
            _ => None,
        }
    }

    #[test]
    fn only_a_known_marker_is_the_transports_failure() {
        assert_eq!(
            code_of(&marked(protocol::NO_CREDENTIAL)).as_deref(),
            Some(NO_CREDENTIAL_CODE)
        );
        assert_eq!(
            code_of(&marked(protocol::UNKNOWN_HOST)).as_deref(),
            Some(UNKNOWN_HOST_CODE)
        );
        assert_eq!(code_of(&marked("spoofed")), None);
        assert_eq!(
            code_of(&DaemonResponse::new(502, Vec::new(), Vec::new())),
            None
        );
    }
}
