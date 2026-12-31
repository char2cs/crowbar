use transport::{Endpoint, PairingLink};

use crate::meeting::introduction::Introduction;

#[derive(Debug, Clone)]
pub(crate) struct Computer {
    pub(crate) name: String,
    pub(crate) introduction: Introduction,
}

impl Computer {
    pub(crate) fn known_by(introduction: Introduction) -> Self {
        let name = match &introduction {
            Introduction::Scanned(link) | Introduction::Sent(link) => name_in(link),
            Introduction::Address { endpoint, .. } => host_of(endpoint).to_owned(),
        };
        Self { name, introduction }
    }

    pub(crate) fn fingerprint(&self) -> Vec<String> {
        let Introduction::Address { fingerprint, .. } = &self.introduction else {
            return Vec::new();
        };
        let digits = fingerprint
            .split_once(':')
            .map_or(fingerprint.as_str(), |(_, digits)| digits);
        digits.split_whitespace().map(str::to_owned).collect()
    }
}

pub(crate) fn name_in(link: &PairingLink) -> String {
    let address = link.addresses().first().map(Endpoint::to_string);
    let address = address.unwrap_or_default();
    link.name().unwrap_or(host_of(&address)).to_owned()
}

pub(crate) fn host_of(endpoint: &str) -> &str {
    let host = endpoint.rsplit_once(':').map_or(endpoint, |(host, _)| host);
    host.trim_start_matches('[').trim_end_matches(']')
}

#[cfg(test)]
mod tests {
    use super::*;

    const DIGEST: &str = "7c1e94ab03fd5e62b8d04f177c1e94ab7c1e94ab7c1e94ab7c1e94ab7c1e94ab";

    #[test]
    fn a_computer_without_a_name_is_called_by_its_address() {
        const CASES: [(&str, &str); 3] = [
            ("a=studio-mac.local:3737&n=Studio%20Mac", "Studio Mac"),
            ("a=studio-mac.local:3737", "studio-mac.local"),
            ("a=[fd00::2]:3737", "fd00::2"),
        ];
        for (query, wanted) in CASES {
            let text = format!("crowbar://pair?{query}&c=482913&f={DIGEST}");
            let link = PairingLink::parse(&text).unwrap();
            let computer = Computer::known_by(Introduction::Scanned(Box::new(link)));
            assert_eq!(computer.name, wanted);
        }
    }

    #[test]
    fn a_fingerprint_is_shown_in_groups_of_four() {
        let computer = Computer::known_by(Introduction::Address {
            endpoint: "studio-mac.local:3737".into(),
            fingerprint: "SHA256:7c1e 94ab 03fd 5e62 b8d0 4f17".into(),
        });
        let groups = ["7c1e", "94ab", "03fd", "5e62", "b8d0", "4f17"];
        assert_eq!(computer.fingerprint(), groups);
    }
}
