use serde::Deserialize;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "lowercase")]
pub enum Desired {
    Enabled,
    Disabled,
    Uninstalling,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_desired_state_decodes_from_its_wire_word() {
        let cases = [
            ("enabled", Desired::Enabled),
            ("disabled", Desired::Disabled),
            ("uninstalling", Desired::Uninstalling),
        ];
        for (word, expected) in cases {
            let decoded: Desired = serde_json::from_str(&format!("\"{word}\"")).unwrap();
            assert_eq!(decoded, expected, "{word}");
        }
    }
}
