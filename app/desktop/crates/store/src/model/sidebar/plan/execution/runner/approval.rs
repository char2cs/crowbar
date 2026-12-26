use crate::error::Error;
use crate::model::live::{Outcome, PlanError};

const NEEDS_APPROVAL: &str = "needs_approval";

pub(super) fn asked(error: &PlanError) -> Option<Outcome> {
    let PlanError::Daemon(Error::Daemon(daemonapi::Error::Refused {
        code,
        message,
        data,
        ..
    })) = error
    else {
        return None;
    };
    let wanted = code.as_deref() == Some(NEEDS_APPROVAL);
    let extension = data.get("extension").filter(|_| wanted)?.as_str()?;
    Some(Outcome::NeedsApproval {
        extension: extension.to_owned(),
        message: message.clone(),
    })
}

#[cfg(test)]
mod tests {
    use serde_json::{Value, json};

    use super::*;

    fn refused(
        code: &str,
        data: Value,
    ) -> Option<Outcome> {
        asked(&PlanError::Daemon(Error::Daemon(
            daemonapi::Error::Refused {
                path: "/v1/x".into(),
                status: 403,
                code: Some(code.into()),
                message: "ask first".into(),
                data: Box::new(data),
            },
        )))
    }

    #[test]
    fn only_the_approval_code_naming_an_extension_asks_for_approval() {
        let asked = Outcome::NeedsApproval {
            extension: "git".into(),
            message: "ask first".into(),
        };
        let found = [
            refused("needs_approval", json!({"extension": "git"})),
            refused("forbidden", json!({"extension": "git"})),
            refused("needs_approval", Value::Null),
            refused("needs_approval", json!({"extension": 1})),
        ];
        assert_eq!(found, [Some(asked), None, None, None]);
    }
}
