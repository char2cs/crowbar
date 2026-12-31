use crate::error::Error;
use crate::host::hosts::Endpoint;

pub(crate) struct Unrecorded {
    pub(crate) stage: &'static str,
    pub(crate) cause: String,
    pub(crate) rollback: String,
}

impl Unrecorded {
    pub(crate) fn told(
        self,
        endpoint: &Endpoint,
        revoked: Result<(), Error>,
    ) -> Error {
        let revoked = revoked.map_or_else(
            |why| format!("revoking the token on the host failed: {why}"),
            |()| "the host revoked the token".to_owned(),
        );
        Error::NotRecorded {
            endpoint: endpoint.to_string(),
            stage: self.stage,
            cause: self.cause,
            cleanup: format!("{}; {revoked}", self.rollback),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn told(revoked: Result<(), Error>) -> String {
        let unrecorded = Unrecorded {
            stage: "keychain",
            cause: "full".into(),
            rollback: "unchanged".into(),
        };
        let endpoint = Endpoint::parse("a.local:1").unwrap();
        unrecorded.told(&endpoint, revoked).to_string()
    }

    #[test]
    fn it_says_what_was_undone_and_what_was_not() {
        let undone = told(Ok(()));
        assert!(
            undone.ends_with("unchanged; the host revoked the token"),
            "{undone}"
        );
        let failed = told(Err(Error::CodeRefused));
        assert!(
            failed.contains("revoking the token on the host failed: "),
            "{failed}"
        );
    }
}
