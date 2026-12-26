use crate::crowbar::extension::types::{ToolOutcome, ToolResult};

pub fn result() -> ToolResult {
    ToolResult {
        text: "out".into(),
        images: vec![("a.png".into(), vec![0, 1, 255]), ("b".into(), Vec::new())],
        is_error: true,
    }
}

pub fn outcome_for(name: &str) -> Option<ToolOutcome> {
    match name {
        "done" => Some(ToolOutcome::Done(result())),
        "pending" => Some(ToolOutcome::Pending("wait-1".into())),
        _ => None,
    }
}
