use serde::Deserialize;

#[derive(Deserialize)]
pub(super) struct Param {
    id: String,
    value: String,
}

impl Param {
    pub(super) fn pair(self) -> (String, String) {
        (self.id, self.value)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_param_is_its_id_with_its_value() {
        let param: Param = serde_json::from_str(r#"{"id":"file","value":"a.rs"}"#).unwrap();
        assert_eq!(param.pair(), ("file".to_owned(), "a.rs".to_owned()));
    }
}
