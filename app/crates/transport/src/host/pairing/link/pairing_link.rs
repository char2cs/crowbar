use std::borrow::Cow;
use std::fmt;

use crate::host::hosts::{Endpoint, KnownHost};
use crate::host::pairing::link::computer_name::computer_name;
use crate::host::pairing::link::link_error::LinkError;
use crate::transport::{CertificateDigest, Host, Pin, digest_of_hex, display_fingerprint};

const PREFIX: &str = "crowbar://pair";
const ADDRESS: &str = "a";
const CODE: &str = "c";
const FINGERPRINT: &str = "f";
const NAME: &str = "n";
const CODE_DIGITS: usize = 6;
const MAX_ADDRESSES: usize = 16;

type Fields<'a> = Vec<(Cow<'a, str>, Cow<'a, str>)>;

#[derive(Clone, PartialEq, Eq)]
pub struct PairingLink {
    addresses: Vec<Endpoint>,
    code: String,
    fingerprint: CertificateDigest,
    name: Option<String>,
}

impl fmt::Debug for PairingLink {
    fn fmt(
        &self,
        f: &mut fmt::Formatter<'_>,
    ) -> fmt::Result {
        f.debug_struct("PairingLink")
            .field("addresses", &self.addresses)
            .field("name", &self.name)
            .finish_non_exhaustive()
    }
}

impl PairingLink {
    pub fn parse(text: &str) -> Result<Self, LinkError> {
        let (prefix, query) = text.split_once('?').unwrap_or((text, ""));
        if !prefix.eq_ignore_ascii_case(PREFIX) {
            return Err(LinkError::NotPairing);
        }
        let fields: Fields<'_> = form_urlencoded::parse(query.as_bytes()).collect();
        Ok(Self {
            addresses: addresses(&fields)?,
            code: code(&fields)?,
            fingerprint: digest_of_hex(first(&fields, FINGERPRINT))
                .ok_or(LinkError::Fingerprint)?,
            name: computer_name(first(&fields, NAME)),
        })
    }

    #[must_use]
    pub fn addresses(&self) -> &[Endpoint] {
        &self.addresses
    }

    #[must_use]
    pub fn name(&self) -> Option<&str> {
        self.name.as_deref()
    }

    #[must_use]
    pub fn fingerprint(&self) -> String {
        display_fingerprint(&self.fingerprint)
    }

    pub(crate) fn code(&self) -> &str {
        &self.code
    }

    pub(crate) fn hosts(&self) -> Vec<Host> {
        let pinned = |endpoint: &Endpoint| Host {
            endpoint: endpoint.clone(),
            pin: Pin::Paired(self.fingerprint),
        };
        self.addresses.iter().map(pinned).collect()
    }

    pub(crate) fn known_at(
        &self,
        answered: Endpoint,
        before: Option<KnownHost>,
    ) -> KnownHost {
        before
            .unwrap_or_else(|| KnownHost::at(answered.clone()))
            .moved_to(answered, self.addresses.clone())
            .named(self.name.clone())
    }
}

fn first<'a>(
    fields: &'a Fields<'_>,
    wanted: &str,
) -> &'a str {
    fields
        .iter()
        .find(|(field, _)| field == wanted)
        .map_or("", |(_, value)| value)
}

fn addresses(fields: &Fields<'_>) -> Result<Vec<Endpoint>, LinkError> {
    let named: Vec<&str> = fields
        .iter()
        .filter(|(field, _)| field == ADDRESS)
        .map(|(_, value)| value.as_ref())
        .collect();
    if named.is_empty() {
        return Err(LinkError::NoAddress);
    }
    if named.len() > MAX_ADDRESSES {
        return Err(LinkError::TooManyAddresses(MAX_ADDRESSES));
    }
    named
        .into_iter()
        .map(|text| Endpoint::parse(text).map_err(|error| LinkError::Address(error.to_string())))
        .collect()
}

fn code(fields: &Fields<'_>) -> Result<String, LinkError> {
    let code = first(fields, CODE);
    if code.len() != CODE_DIGITS || !code.bytes().all(|byte| byte.is_ascii_digit()) {
        return Err(LinkError::Code);
    }
    Ok(code.to_owned())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::host::pairing::link::computer_name::MAX_NAME_CHARS;

    const DIGEST: &str = "7c1e94ab7c1e94ab7c1e94ab7c1e94ab7c1e94ab7c1e94ab7c1e94ab7c1e94ab";

    fn link(query: &str) -> Result<PairingLink, LinkError> {
        PairingLink::parse(&format!(
            "crowbar://pair?{}",
            query.replace("DIGEST", DIGEST)
        ))
    }

    type Read = (&'static str, &'static [&'static str], Option<&'static str>);

    const CASES: [Read; 9] = [
        (
            "a=studio-mac.local:3737&a=100.64.0.7:3737&c=482913&f=DIGEST&n=Studio%20Mac",
            &["studio-mac.local:3737", "100.64.0.7:3737"],
            Some("Studio Mac"),
        ),
        (
            "a=[fd00::2]:3737&c=482913&f=DIGEST",
            &["[fd00::2]:3737"],
            None,
        ),
        (
            "a=%5Bfd00%3A%3A2%5D%3A3737&c=482913&f=DIGEST",
            &["[fd00::2]:3737"],
            None,
        ),
        (
            "v=2&n=Studio+Mac&f=DIGEST&later=%FF&c=482913&a=a.local:1",
            &["a.local:1"],
            Some("Studio Mac"),
        ),
        (
            "a=a.local:1&c=482913&f=DIGEST&n=%0AStu%00dio%1B%7F",
            &["a.local:1"],
            Some("Studio"),
        ),
        (
            "a=a.local:1&c=482913&f=DIGEST&n=%0A%20",
            &["a.local:1"],
            None,
        ),
        (
            "a=a.local:1&c=482913&f=DIGEST&n=%C3%9Cber%20%F0%9F%8E%9B",
            &["a.local:1"],
            Some("\u{dc}ber \u{1f39b}"),
        ),
        (
            "a=a.local:1&c=482913&f=DIGEST&n=%FF",
            &["a.local:1"],
            Some("\u{fffd}"),
        ),
        ("a=a.local:1&c=000000&f=DIGEST&n=", &["a.local:1"], None),
    ];

    #[test]
    fn a_link_gives_its_addresses_in_order_and_a_name_fit_to_show() {
        for (query, addresses, name) in CASES {
            let link = link(query).unwrap_or_else(|error| panic!("{query}: {error}"));
            let read: Vec<String> = link.addresses().iter().map(ToString::to_string).collect();
            assert_eq!(read, addresses, "{query}");
            assert_eq!(link.name(), name, "{query}");
            assert_eq!(link.hosts().len(), addresses.len(), "{query}");
        }
    }

    #[test]
    fn a_link_shows_the_same_24_digits_as_a_computer_that_is_asked() {
        let link = link("a=a.local:1&c=482913&f=DIGEST").unwrap();
        let shown = "SHA256:7c1e 94ab 7c1e 94ab 7c1e 94ab";
        assert_eq!(link.fingerprint(), shown);
    }

    #[test]
    fn a_long_name_is_cut_at_64_characters_and_not_at_bytes() {
        let query = format!("a=a.local:1&c=482913&f=DIGEST&n={}", "%C3%BC".repeat(65));
        let link = link(&query).unwrap();
        assert_eq!(link.name(), Some("\u{fc}".repeat(64).as_str()));
    }

    fn refusals() -> [(&'static str, LinkError); 13] {
        let address =
            |text: &str| LinkError::Address(Endpoint::parse(text).unwrap_err().to_string());
        [
            ("", LinkError::NoAddress),
            ("c=482913&f=DIGEST", LinkError::NoAddress),
            ("a=&c=482913&f=DIGEST", address("")),
            ("a=studio&c=482913&f=DIGEST", address("studio")),
            ("a=fd00::2:3737&c=482913&f=DIGEST", address("fd00::2:3737")),
            ("a=a.local:1&a=x:0&c=482913&f=DIGEST", address("x:0")),
            ("a=a.local:1&f=DIGEST", LinkError::Code),
            ("a=a.local:1&c=48291&f=DIGEST", LinkError::Code),
            ("a=a.local:1&c=4829131&f=DIGEST", LinkError::Code),
            ("a=a.local:1&c=%2B82913&f=DIGEST", LinkError::Code),
            ("a=a.local:1&c=482913", LinkError::Fingerprint),
            ("a=a.local:1&c=482913&f=7c1e94ab", LinkError::Fingerprint),
            ("a=a.local:1&c=482913&f=DIGEST0", LinkError::Fingerprint),
        ]
    }

    #[test]
    fn a_link_that_cannot_pair_says_which_part_is_wrong() {
        for (query, error) in refusals() {
            assert_eq!(link(query), Err(error), "{query}");
        }
        let many = "a=a.local:1&".repeat(17);
        assert_eq!(link(&many), Err(LinkError::TooManyAddresses(16)));
    }

    const FOREIGN: [&str; 6] = [
        "",
        "crowbar",
        "https://pair?a=a.local:1",
        "crowbar://host-1/v1/threads",
        "crowbar://pairs?a=a.local:1",
        " crowbar://pair?a=a.local:1",
    ];

    #[test]
    fn anything_else_is_not_a_pairing_link() {
        for text in FOREIGN {
            assert_eq!(
                PairingLink::parse(text),
                Err(LinkError::NotPairing),
                "{text}"
            );
        }
    }

    const ROUNDS: usize = 20_000;
    const MAX_BYTES: usize = 200;

    fn random_text() -> String {
        let mut bytes = [0u8; MAX_BYTES + 1];
        getrandom::fill(&mut bytes).unwrap();
        let length = usize::from(bytes[MAX_BYTES]) % MAX_BYTES;
        String::from_utf8_lossy(&bytes[..length]).into_owned()
    }

    #[test]
    fn random_bytes_never_panic_and_never_pair() {
        for _ in 0..ROUNDS {
            let noise = random_text();
            assert_eq!(PairingLink::parse(&noise), Err(LinkError::NotPairing));
            assert!(link(&noise).is_err(), "{noise:?}");
            let named = format!("a=a.local:1&c=482913&f=DIGEST&n={}", noise.replace('&', ""));
            let read = link(&named).unwrap();
            let name = read.name().unwrap_or_default();
            assert!(name.chars().count() <= MAX_NAME_CHARS, "{noise:?}");
            assert!(!name.contains(char::is_control), "{noise:?}");
        }
    }

    #[test]
    fn the_code_is_not_in_what_is_logged() {
        let link = link("a=a.local:1&c=482913&f=DIGEST").unwrap();
        assert!(!format!("{link:?}").contains("482913"));
        assert_eq!(link.code(), "482913");
    }
}
