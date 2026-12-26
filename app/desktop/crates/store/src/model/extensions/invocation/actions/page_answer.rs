use daemonapi::Error;
use protocol::{DisplayText, ErrorCode, RpcError};
use serde_json::Value;

const UNREADABLE: &str = "the answer could not be read";
const NO_HOST: &str = "the host of this page is not known";

pub(crate) fn of(answer: daemonapi::Result<Value>) -> Result<Value, RpcError> {
    let data = answer.map_err(|error| refused(&error))?;
    value_of(&data).ok_or_else(|| rpc(ErrorCode::Rejected, UNREADABLE))
}

pub(crate) fn no_host() -> RpcError {
    rpc(ErrorCode::Unavailable, NO_HOST)
}

fn value_of(data: &Value) -> Option<Value> {
    let text = match data.get("value") {
        Some(value) => value.as_str()?,
        None => "",
    };
    if text.is_empty() {
        return Some(Value::Null);
    }
    serde_json::from_str(text).ok()
}

fn refused(error: &Error) -> RpcError {
    let code = match error {
        Error::Refused { code, .. } => code_of(code.as_deref()),
        Error::Request { .. } | Error::Stream(_) => ErrorCode::Unavailable,
        _ => ErrorCode::Rejected,
    };
    rpc(code, &error.to_string())
}

fn code_of(problem: Option<&str>) -> ErrorCode {
    match problem {
        Some("needs_approval") => ErrorCode::NeedsApproval,
        Some("forbidden") => ErrorCode::PermissionDenied,
        Some("invalid_argument") => ErrorCode::InvalidParams,
        Some("unavailable") => ErrorCode::Unavailable,
        _ => ErrorCode::Rejected,
    }
}

fn rpc(
    code: ErrorCode,
    message: &str,
) -> RpcError {
    RpcError::new(code, fitted(message))
}

pub(crate) fn fitted(mut message: &str) -> DisplayText {
    loop {
        match DisplayText::new(message) {
            Ok(text) => return text,
            Err(error) => tracing::debug!(%error, "a page message is cut"),
        }
        message = shorter(message);
    }
}

fn shorter(message: &str) -> &str {
    let end = message.floor_char_boundary(message.len().saturating_sub(1));
    message.get(..end).unwrap_or_default()
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    fn refusal(code: Option<&str>) -> daemonapi::Result<Value> {
        Err(Error::Refused {
            path: "/v1/ext/git/action".into(),
            status: 403,
            code: code.map(Into::into),
            message: "not now".into(),
            data: Box::default(),
        })
    }

    const CASES: [(Option<&str>, ErrorCode); 6] = [
        (Some("needs_approval"), ErrorCode::NeedsApproval),
        (Some("forbidden"), ErrorCode::PermissionDenied),
        (Some("invalid_argument"), ErrorCode::InvalidParams),
        (Some("unavailable"), ErrorCode::Unavailable),
        (Some("conflict"), ErrorCode::Rejected),
        (None, ErrorCode::Rejected),
    ];

    #[test]
    fn a_refusal_maps_by_its_code_and_keeps_the_daemons_message() {
        for (code, mapped) in CASES {
            let error = of(refusal(code)).unwrap_err();
            assert_eq!(error.code(), mapped, "{code:?}");
            assert_eq!(error.message().as_str(), "not now", "{code:?}");
        }
    }

    #[test]
    fn a_value_is_the_parsed_text_and_no_transport_is_unavailable() {
        let cases = [
            (json!({"value": "{\"a\":[1]}"}), Ok(json!({"a": [1]}))),
            (json!({"value": ""}), Ok(Value::Null)),
            (json!({}), Ok(Value::Null)),
            (json!({"value": "{"}), Err(ErrorCode::Rejected)),
            (json!({"value": 4}), Err(ErrorCode::Rejected)),
        ];
        for (data, expected) in cases {
            let read = of(Ok(data.clone())).map_err(|error| error.code());
            assert_eq!(read, expected, "{data}");
        }
        let lost = Error::Request {
            path: "/v1/x".into(),
            source: protocol::Error::Interrupted,
        };
        assert_eq!(of(Err(lost)).unwrap_err().code(), ErrorCode::Unavailable);
        let long = "é".repeat(2000);
        assert_eq!(fitted(&long).as_str().len(), 1024, "cut to what fits");
    }
}
