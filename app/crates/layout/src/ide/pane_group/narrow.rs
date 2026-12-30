use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub enum Narrow {
    Below,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn below_is_stored_by_its_name() {
        let written = serde_json::to_value(Narrow::Below).unwrap();
        assert_eq!(written, serde_json::json!("below"));
    }
}
