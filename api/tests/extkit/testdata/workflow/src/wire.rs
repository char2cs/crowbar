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

pub fn quoted(value: &str) -> String {
    format!("\"{}\"", value.replace('\\', "\\\\").replace('"', "\\\""))
}

pub fn require<T>(value: Option<T>, what: &str) -> Result<T, Error> {
    value.ok_or_else(|| Error::Invalid(format!("missing {what}")))
}
