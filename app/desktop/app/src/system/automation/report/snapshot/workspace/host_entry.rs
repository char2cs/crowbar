use serde::Serialize;
use sidebar::{Host, HostChoice};

#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub(crate) struct HostEntry {
    name: String,
    state: &'static str,
}

impl HostEntry {
    pub(crate) fn listed<S: HostChoice>(source: &S) -> Vec<Self> {
        source.hosts().into_iter().map(Self::of).collect()
    }

    fn of(host: Host) -> Self {
        Self {
            state: host.state.label(),
            name: host.name,
        }
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{HostId, HostKind, HostState};

    use super::*;

    #[test]
    fn a_host_is_named_with_the_words_for_its_state() {
        let host = Host {
            id: HostId::from("h"),
            name: "old".to_owned(),
            kind: HostKind::Remote,
            state: HostState::UpdateRequired,
            endpoint: None,
        };
        let entry = HostEntry::of(host);
        assert_eq!(
            serde_json::to_string(&entry).unwrap(),
            r#"{"name":"old","state":"Update Crowbar on this host"}"#
        );
    }
}
