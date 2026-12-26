use protocol::{ExtensionId, HostId};

pub(crate) const STORE_ID_BYTES: usize = 16;
pub(crate) const BROWSER_STORE: [u8; STORE_ID_BYTES] = *b"crowbar.browser!";

pub(crate) fn store_identifier(
    (host, extension): (&HostId, &ExtensionId),
    install: &str,
) -> [u8; STORE_ID_BYTES] {
    const OFFSET_BASIS: u128 = 0x6c62_2727_e07b_b014_62b8_2175_6295_c58d;
    const PRIME: u128 = 0x0000_0000_0100_0000_0000_0000_0000_013b;
    let owner = [host.as_str(), "\0", extension.as_str(), "\0", install].concat();
    let hash = owner.bytes().fold(OFFSET_BASIS, |hash, byte| {
        (hash ^ u128::from(byte)).wrapping_mul(PRIME)
    });
    hash.to_be_bytes()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn stores_are_stable_and_differ_by_host_extension_and_install() {
        let local = HostId::new("local").unwrap();
        let box_host = HostId::new("build-box").unwrap();
        let git = ExtensionId::new("git").unwrap();
        let draw = ExtensionId::new("draw").unwrap();
        let base = store_identifier((&local, &git), "i1");
        assert_eq!(base, store_identifier((&local, &git), "i1"), "stable");
        let others = [
            ("extension", store_identifier((&local, &draw), "i1")),
            ("host", store_identifier((&box_host, &git), "i1")),
            ("install", store_identifier((&local, &git), "i2")),
        ];
        for (name, other) in others {
            assert_ne!(base, other, "{name}");
        }
    }
}
