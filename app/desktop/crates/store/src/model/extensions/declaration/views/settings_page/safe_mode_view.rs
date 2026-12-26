use serde::Deserialize;

#[derive(Debug, Clone, Default, PartialEq, Deserialize)]
pub(crate) struct SafeModeView {
    pub active: bool,
    #[serde(default)]
    pub blamed: Vec<String>,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn safe_mode_decodes_with_or_without_blame() {
        let cases = [
            (r#"{"active":true,"blamed":["dw"]}"#, true, vec!["dw"]),
            (r#"{"active":false}"#, false, vec![]),
        ];
        for (text, active, blamed) in cases {
            let view: SafeModeView = serde_json::from_str(text).unwrap();
            assert_eq!(view.active, active);
            assert_eq!(view.blamed, blamed);
        }
    }
}
