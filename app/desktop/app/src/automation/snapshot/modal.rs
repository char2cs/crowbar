use serde::Serialize;

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct Modal {
    name: &'static str,
}

impl Modal {
    pub(crate) fn named(name: &'static str) -> Self {
        Self { name }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_modal_serialises_under_its_name() {
        let text = serde_json::to_string(&Modal::named("new-thread")).unwrap();
        assert_eq!(text, r#"{"name":"new-thread"}"#);
    }
}
