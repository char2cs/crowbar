use std::io::{self, ErrorKind};
use std::net::{IpAddr, SocketAddr};

use crate::error::Error;
use crate::host::hosts::address::endpoint::Endpoint;

pub(crate) fn unconnected(
    endpoint: &Endpoint,
    addrs: &[SocketAddr],
    source: io::Error,
) -> Error {
    let endpoint = endpoint.to_string();
    let is_near = addrs.iter().all(|addr| is_in_local_network(addr.ip()));
    if is_near && source.kind() == ErrorKind::HostUnreachable {
        return Error::LocalNetworkClosed { endpoint, source };
    }
    Error::Unreachable { endpoint, source }
}

fn is_in_local_network(address: IpAddr) -> bool {
    match address {
        IpAddr::V4(address) => address.is_private() || address.is_link_local(),
        IpAddr::V6(address) => address.is_unique_local() || address.is_unicast_link_local(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (&'static [&'static str], ErrorKind, &'static str);

    const CASES: [Case; 6] = [
        (&["10.0.0.2:1"], ErrorKind::HostUnreachable, "closed"),
        (
            &["192.168.1.4:1", "[fd00::2]:1", "[fe80::2]:1"],
            ErrorKind::HostUnreachable,
            "closed",
        ),
        (&["10.0.0.2:1"], ErrorKind::ConnectionRefused, "unreachable"),
        (
            &["93.184.216.34:1"],
            ErrorKind::HostUnreachable,
            "unreachable",
        ),
        (
            &["10.0.0.2:1", "93.184.216.34:1"],
            ErrorKind::HostUnreachable,
            "unreachable",
        ),
        (&["100.64.0.7:1"], ErrorKind::HostUnreachable, "unreachable"),
    ];

    #[test]
    fn a_near_address_without_a_way_to_it_is_a_closed_local_network() {
        let endpoint = Endpoint::parse("studio-mac.local:1").unwrap();
        for (addrs, kind, wanted) in CASES {
            let addrs: Vec<SocketAddr> = addrs.iter().map(|addr| addr.parse().unwrap()).collect();
            let seen = match unconnected(&endpoint, &addrs, kind.into()) {
                Error::LocalNetworkClosed { .. } => "closed",
                Error::Unreachable { .. } => "unreachable",
                other => panic!("unexpected {other}"),
            };
            assert_eq!(seen, wanted, "{addrs:?} {kind:?}");
        }
    }
}
