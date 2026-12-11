use serde::Deserialize;

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct Change {
    pub cursor: u64,
    pub id: String,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_change_names_its_extension_and_its_place_in_the_stream() {
        let change: Change =
            serde_json::from_str(r#"{"cursor":7,"id":"git","state":"installed"}"#).unwrap();
        assert_eq!((change.cursor, change.id.as_str()), (7, "git"));
    }
}
