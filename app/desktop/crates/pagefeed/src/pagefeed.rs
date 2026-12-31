use protocol::{DisplayText, HostId, PairedHost};
use store::HostSpec;

#[must_use]
pub fn page_hosts(hosts: &[HostSpec]) -> Vec<PairedHost> {
    hosts.iter().filter_map(described).collect()
}

fn described(spec: &HostSpec) -> Option<PairedHost> {
    let endpoint = spec.endpoint.as_deref()?;
    let host = (
        HostId::new(&spec.id),
        DisplayText::new(&spec.name),
        DisplayText::new(endpoint),
    );
    if let (Ok(id), Ok(name), Ok(endpoint)) = host {
        return Some(PairedHost { id, name, endpoint });
    }
    tracing::warn!(host = %spec.id, "a paired host cannot be described to the pages");
    None
}

#[cfg(test)]
mod tests {
    use super::*;

    fn studio(
        id: &str,
        endpoint: Option<&str>,
    ) -> HostSpec {
        HostSpec {
            id: id.into(),
            name: "studio".into(),
            endpoint: endpoint.map(str::to_owned),
        }
    }

    #[test]
    fn only_hosts_with_an_address_and_an_id_are_told_to_the_pages() {
        let cases = [
            ("h1", Some("127.0.0.1:4747"), 1),
            ("h1", None, 0),
            ("no host", Some("127.0.0.1:4747"), 0),
        ];
        for (id, endpoint, told) in cases {
            let spec = studio(id, endpoint);
            assert_eq!(page_hosts(&[spec]).len(), told, "{id} at {endpoint:?}");
        }
    }
}
