use crate::schema::Scope;
use crate::values::Key;
use crate::values::Value;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum Condition {
    Equals(Key, Value),
    Capability(String),
    Known(Key),
}

impl Condition {
    pub(crate) fn equals(
        key: impl Into<Key>,
        value: impl Into<Value>,
    ) -> Self {
        Self::Equals(key.into(), value.into())
    }

    pub(crate) fn capability(name: impl Into<String>) -> Self {
        Self::Capability(name.into())
    }

    pub(crate) fn known(key: impl Into<Key>) -> Self {
        Self::Known(key.into())
    }

    pub(crate) fn holds(
        &self,
        scope: &Scope<'_>,
    ) -> bool {
        match self {
            Self::Equals(key, value) => scope.lookup(key) == Some(value),
            Self::Capability(name) => scope.capabilities.contains(name),
            Self::Known(key) => scope.values.get(key).is_some(),
        }
    }
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeSet;

    use super::*;
    use crate::schema::Client;
    use crate::values::Values;

    fn holds(condition: &Condition) -> bool {
        let values = Values::default().with("engine", "custom");
        let defaults = Values::default().with("zoom", 100.0);
        let capabilities = BTreeSet::from(["browser.clearData".to_owned()]);
        condition.holds(&Scope {
            values: &values,
            defaults: &defaults,
            capabilities: &capabilities,
            client: &Client::Desktop,
        })
    }

    #[test]
    fn leaf_rules() {
        assert!(
            holds(&Condition::equals("engine", "custom")),
            "stored value"
        );
        assert!(holds(&Condition::equals("zoom", 100.0)), "default value");
        assert!(
            !holds(&Condition::equals("engine", "google")),
            "different value"
        );
        assert!(
            holds(&Condition::capability("browser.clearData")),
            "present capability"
        );
        assert!(
            !holds(&Condition::capability("hosts.add")),
            "absent capability"
        );
        assert!(holds(&Condition::known("engine")), "stored value");
        assert!(!holds(&Condition::known("zoom")), "only a default");
    }
}
