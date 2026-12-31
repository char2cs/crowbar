use std::collections::{BTreeMap, BTreeSet};
use std::sync::Arc;

use crate::schema::Client;
use crate::values::Values;
use crate::values::entry::Choice;
use crate::values::entry::EngineHost;

#[derive(Debug, Clone, Default, PartialEq)]
pub struct Snapshot {
    pub(crate) values: Values,
    pub(crate) capabilities: BTreeSet<String>,
    pub(crate) choices: BTreeMap<String, Arc<[Choice]>>,
    pub(crate) engine_hosts: Vec<EngineHost>,
    pub(crate) engine_host: String,
    pub(crate) client: Client,
}

impl Snapshot {
    pub fn new(values: Values) -> Self {
        Self {
            values,
            ..Self::default()
        }
    }

    #[must_use]
    pub fn with_capability(
        mut self,
        name: &str,
    ) -> Self {
        self.capabilities.insert(name.to_owned());
        self
    }

    #[must_use]
    pub fn on(
        mut self,
        client: Client,
    ) -> Self {
        self.client = client;
        self
    }

    #[must_use]
    pub fn with_choices(
        mut self,
        provider: &str,
        choices: Vec<Choice>,
    ) -> Self {
        self.choices.insert(provider.to_owned(), choices.into());
        self
    }

    #[must_use]
    pub fn with_engine_hosts(
        mut self,
        all: Vec<EngineHost>,
        chosen: &str,
    ) -> Self {
        self.engine_hosts = all;
        chosen.clone_into(&mut self.engine_host);
        self
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::values::entry::Value;

    #[test]
    fn builders_collect_capabilities_and_choices() {
        let snapshot = Snapshot::new(Values::default().with("a", Value::Bool(true)))
            .with_capability("browser.clearData")
            .with_choices("fonts", vec![Choice::new("CalSansUI", "CalSansUI")]);
        assert!(snapshot.capabilities.contains("browser.clearData"));
        assert_eq!(
            snapshot.choices.get("fonts").map(|list| list.len()),
            Some(1)
        );
        assert!(snapshot.values.get(&"a".into()).is_some());
    }
}
