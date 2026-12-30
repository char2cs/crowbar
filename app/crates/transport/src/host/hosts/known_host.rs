use serde::{Deserialize, Serialize};
use serde_json::{Map, Value};

use crate::host::hosts::address::Endpoint;

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub struct KnownHost {
    endpoint: Endpoint,
    #[serde(
        default,
        rename = "otherAddresses",
        skip_serializing_if = "Vec::is_empty"
    )]
    others: Vec<Endpoint>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    name: Option<String>,
    #[serde(flatten)]
    unknown: Map<String, Value>,
}

impl KnownHost {
    #[must_use]
    pub fn new(
        endpoint: Endpoint,
        others: Vec<Endpoint>,
        name: Option<String>,
    ) -> Self {
        Self {
            others: without(&endpoint, others),
            endpoint,
            name,
            unknown: Map::new(),
        }
    }

    pub(crate) fn at(endpoint: Endpoint) -> Self {
        Self::new(endpoint, Vec::new(), None)
    }

    #[must_use]
    pub fn endpoint(&self) -> &Endpoint {
        &self.endpoint
    }

    #[must_use]
    pub fn others(&self) -> &[Endpoint] {
        &self.others
    }

    #[must_use]
    pub fn name(&self) -> Option<&str> {
        self.name.as_deref()
    }

    pub(crate) fn addresses(&self) -> Vec<Endpoint> {
        std::iter::once(&self.endpoint)
            .chain(&self.others)
            .cloned()
            .collect()
    }

    pub(crate) fn only_at(
        &self,
        endpoint: Endpoint,
    ) -> Self {
        Self {
            endpoint,
            others: Vec::new(),
            ..self.clone()
        }
    }

    pub(crate) fn first_at(
        &self,
        endpoint: Endpoint,
    ) -> Self {
        if !self.others.contains(&endpoint) {
            return self.clone();
        }
        Self {
            others: without(&endpoint, self.addresses()),
            endpoint,
            ..self.clone()
        }
    }
}

fn without(
    first: &Endpoint,
    addresses: Vec<Endpoint>,
) -> Vec<Endpoint> {
    let mut kept = addresses.into_iter().fold(vec![first.clone()], with_new);
    kept.split_off(1)
}

fn with_new(
    mut kept: Vec<Endpoint>,
    address: Endpoint,
) -> Vec<Endpoint> {
    if !kept.contains(&address) {
        kept.push(address);
    }
    kept
}

#[cfg(test)]
mod tests {
    use super::*;

    fn at(text: &str) -> Endpoint {
        Endpoint::parse(text).unwrap()
    }

    fn studio() -> KnownHost {
        KnownHost::new(
            at("a.local:1"),
            vec![at("10.0.0.2:1"), at("a.local:1"), at("10.0.0.2:1")],
            Some("Studio Mac".into()),
        )
    }

    type Change = fn(&KnownHost) -> KnownHost;

    type Case = (&'static str, Change, &'static [&'static str]);

    const CASES: [Case; 5] = [
        (
            "an address it never had is not taken up",
            |host| host.first_at(Endpoint::parse("b.local:1").unwrap()),
            &["a.local:1", "10.0.0.2:1"],
        ),
        (
            "an address is kept once",
            KnownHost::clone,
            &["a.local:1", "10.0.0.2:1"],
        ),
        (
            "the one that answered comes first",
            |host| host.first_at(Endpoint::parse("10.0.0.2:1").unwrap()),
            &["10.0.0.2:1", "a.local:1"],
        ),
        (
            "the first one stays first",
            |host| host.first_at(Endpoint::parse("a.local:1").unwrap()),
            &["a.local:1", "10.0.0.2:1"],
        ),
        (
            "a typed address replaces them all",
            |host| host.only_at(Endpoint::parse("b.local:1").unwrap()),
            &["b.local:1"],
        ),
    ];

    #[test]
    fn the_addresses_change_and_the_name_stays() {
        for (what, change, wanted) in CASES {
            let host = change(&studio());
            let addresses: Vec<String> = host.addresses().iter().map(ToString::to_string).collect();
            assert_eq!(addresses, wanted, "{what}");
            assert_eq!(host.name(), Some("Studio Mac"), "{what}");
        }
    }
}
