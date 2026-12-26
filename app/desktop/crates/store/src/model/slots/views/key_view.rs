use serde::Deserialize;

use crate::slots::views::target_view::TargetView;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct KeyView {
    pub owner: String,
    pub space: String,
    pub target: TargetView,
    pub surface: String,
}

#[cfg(test)]
mod tests {
    use super::*;

    const KEY: &str = r#"{"owner":"git","space":"s1","target":{"kind":"thread","id":"t1"},"surface":"row.subtitle"}"#;

    #[test]
    fn a_key_decodes_from_the_wire() {
        let key: KeyView = serde_json::from_str(KEY).unwrap();
        assert_eq!(key.owner, "git");
        assert_eq!(key.target.id, "t1");
    }
}
