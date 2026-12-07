use serde::Serialize;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct Field {
    name: &'static str,
    value: String,
}

impl Field {
    pub(crate) fn listed(values: Vec<(&'static str, String)>) -> Vec<Self> {
        values
            .into_iter()
            .map(|(name, value)| Self { name, value })
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn fields_keep_their_order_and_serialise_as_name_and_value() {
        let fields = Field::listed(vec![("folder", "/a".to_owned()), ("name", String::new())]);
        let text = serde_json::to_string(&fields).unwrap();
        assert_eq!(
            text,
            r#"[{"name":"folder","value":"/a"},{"name":"name","value":""}]"#
        );
    }
}
