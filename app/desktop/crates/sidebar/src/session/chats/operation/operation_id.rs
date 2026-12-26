use std::sync::Arc;

#[derive(Debug, Clone, PartialEq, Eq, Hash)]
pub struct OperationId(Arc<str>);

impl From<&str> for OperationId {
    fn from(value: &str) -> Self {
        Self(Arc::from(value))
    }
}

impl OperationId {
    pub fn as_str(&self) -> &str {
        &self.0
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn identifiers_compare_by_text() {
        assert_eq!(OperationId::from("a"), OperationId::from("a"));
        assert_ne!(OperationId::from("a"), OperationId::from("b"));
        assert_eq!(OperationId::from("a").as_str(), "a");
    }
}
