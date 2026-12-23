use protocol::{ExtensionId, HostId};

#[derive(Debug, Clone, PartialEq, Eq, Hash)]
pub enum Kind {
    Core,
    Extension {
        scheme: String,
        host: HostId,
        extension: ExtensionId,
        install: String,
    },
    Browser,
}

impl Kind {
    #[must_use]
    pub fn bundle(&self) -> Option<String> {
        let Self::Extension {
            scheme,
            host,
            extension,
            ..
        } = self
        else {
            return None;
        };
        Some(format!("{scheme}://{host}/panes/ext/{extension}/"))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn extension(host: &str) -> Kind {
        Kind::Extension {
            scheme: "crowbar".into(),
            host: HostId::new(host).unwrap(),
            extension: ExtensionId::new("git").unwrap(),
            install: "i1".into(),
        }
    }

    #[test]
    fn only_an_extension_view_has_a_bundle_folder_and_it_is_its_own_on_its_own_host() {
        let cases = [
            (extension("local"), Some("crowbar://local/panes/ext/git/")),
            (
                extension("build-box"),
                Some("crowbar://build-box/panes/ext/git/"),
            ),
            (Kind::Core, None),
            (Kind::Browser, None),
        ];
        for (kind, want) in cases {
            assert_eq!(kind.bundle().as_deref(), want, "{kind:?}");
        }
    }
}
