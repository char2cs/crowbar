use std::collections::BTreeMap;

use protocol::HostId;
use serde_json::{Map, Value};

use crate::host::hosts::address::Endpoint;
use crate::host::hosts::known_host::KnownHost;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub(crate) struct Roster {
    pub(crate) hosts: BTreeMap<HostId, KnownHost>,
    pub(crate) unknown: Map<String, Value>,
}

impl Roster {
    pub(crate) fn put_only_at(
        &mut self,
        host_id: HostId,
        endpoint: Endpoint,
    ) {
        let next = match self.hosts.get(&host_id) {
            Some(host) => host.only_at(endpoint),
            None => KnownHost::at(endpoint),
        };
        self.hosts.insert(host_id, next);
    }

    pub(crate) fn put_first(
        &mut self,
        host_id: &HostId,
        endpoint: Endpoint,
    ) {
        if let Some(host) = self.hosts.get_mut(host_id) {
            *host = host.first_at(endpoint);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn at(text: &str) -> Endpoint {
        Endpoint::parse(text).unwrap()
    }

    #[test]
    fn a_new_address_keeps_the_name_and_an_unknown_host_stays_unknown() {
        let id = HostId::new("host-1").unwrap();
        let mut roster = Roster::default();
        roster.put_first(&id, at("a.local:1"));
        assert_eq!(roster, Roster::default());
        let named = KnownHost::new(at("a.local:1"), vec![], Some("Studio Mac".into()));
        roster.hosts.insert(id.clone(), named);
        roster.put_only_at(id.clone(), at("b.local:1"));
        let host = roster.hosts.get(&id).unwrap();
        assert_eq!(host.endpoint(), &at("b.local:1"));
        assert_eq!(host.name(), Some("Studio Mac"));
    }
}
