use crate::crowbar::extension::types::{ActionResult, Context, Error, FollowUp, ToolResult};

pub fn param(ctx: &Context, key: &str) -> Option<String> {
    ctx.params
        .iter()
        .find(|(name, _)| name == key)
        .map(|(_, value)| value.clone())
}

pub fn done(value: String, then: Option<FollowUp>) -> Result<ActionResult, Error> {
    Ok(ActionResult { value, then })
}

pub fn text(text: String) -> ToolResult {
    ToolResult {
        text,
        images: Vec::new(),
        is_error: false,
    }
}

pub fn string_field(json: &str, key: &str) -> Option<String> {
    let value: serde_json::Value = serde_json::from_str(json).ok()?;
    value.get(key)?.as_str().map(str::to_string)
}

pub fn number_field(json: &str, key: &str) -> Option<u64> {
    let value: serde_json::Value = serde_json::from_str(json).ok()?;
    value.get(key)?.as_u64()
}

pub fn quoted(value: &str) -> String {
    serde_json::to_string(value).unwrap_or_default()
}

pub fn describe(error: &Error) -> String {
    match error {
        Error::Unavailable(message)
        | Error::Invalid(message)
        | Error::NotFound(message)
        | Error::Failed(message) => message.clone(),
        Error::Denied(_) => "denied".to_string(),
        Error::Conflict(_) => "conflict".to_string(),
        Error::Timeout => "timeout".to_string(),
        Error::Cancelled => "cancelled".to_string(),
        Error::Full => "full".to_string(),
    }
}

pub fn require<T>(value: Option<T>, what: &str) -> Result<T, Error> {
    value.ok_or_else(|| Error::Invalid(format!("missing {what}")))
}

pub fn report<T>(name: &str, result: Result<T, Error>) -> String {
    match result {
        Ok(_) => format!("{name}:ok"),
        Err(error) => format!("{name}:{}", describe(&error)),
    }
}

pub fn outcomes(steps: &[String]) -> String {
    serde_json::to_string(steps).unwrap_or_default()
}
