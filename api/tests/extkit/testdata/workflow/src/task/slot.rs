use crate::crowbar::extension::types::{Context, Field, FieldKind, Footer};
use crate::exports::crowbar::extension::guest::SlotItem;
use crate::codec::keys::{MODE_TASK, PARAM_TITLE, SURFACE_FOOTER};

pub fn items(surface: &str, ctxs: &[Context]) -> Vec<Vec<SlotItem>> {
    ctxs.iter().map(|_| footer(surface)).collect()
}

fn footer(surface: &str) -> Vec<SlotItem> {
    if surface != SURFACE_FOOTER {
        return Vec::new();
    }
    vec![SlotItem::Footer(Footer {
        fields: vec![Field {
            id: PARAM_TITLE.to_string(),
            label: "Task".to_string(),
            kind: FieldKind::Text,
            required: true,
            default: None,
            placeholder: Some(MODE_TASK.to_string()),
            pattern: None,
            show_if: None,
        }],
        submit: "workflow.submit".to_string(),
    })]
}
