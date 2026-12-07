use serde::Serialize;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct ToastEntry {
    text: String,
    kind: &'static str,
}

impl ToastEntry {
    pub(crate) fn listed(shown: Vec<(&'static str, String)>) -> Vec<Self> {
        shown
            .into_iter()
            .map(|(kind, text)| Self { text, kind })
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn toasts_keep_their_order_and_serialise_as_text_and_kind() {
        let toasts = ToastEntry::listed(vec![
            ("error", "down".to_owned()),
            ("info", "up".to_owned()),
        ]);
        let text = serde_json::to_string(&toasts).unwrap();
        assert_eq!(
            text,
            r#"[{"text":"down","kind":"error"},{"text":"up","kind":"info"}]"#
        );
    }
}
