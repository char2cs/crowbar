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

pub fn quoted(value: &str) -> String {
    format!("\"{}\"", value.replace('\\', "\\\\").replace('"', "\\\""))
}

pub fn require<T>(value: Option<T>, what: &str) -> Result<T, Error> {
    value.ok_or_else(|| Error::Invalid(format!("missing {what}")))
}
