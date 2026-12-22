use tauri::http;

use crate::host::registry::validate_host_id;

pub(super) const EXTENSION_POLICY: &str = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self'; connect-src crowbar:; frame-src 'none'; form-action 'none'; base-uri 'none'";

const OWN_SOURCE: &str = "'self'";
const NO_SOURCE: &str = "'none'";
const NOTHING_POLICY: &str = "default-src 'none'";
const TRAVERSAL_MARKERS: [&str; 5] = ["..", "%2e", "%2f", "%5c", "\\"];
const EXTENSION_PREFIX: &str = "/v1/ext/";
const BUNDLE_PREFIX: &str = "ui/";

pub(super) struct Bundle<'a> {
    uri: &'a http::Uri,
    extension: &'a str,
    file: &'a str,
}

impl<'a> Bundle<'a> {
    pub(super) fn of(uri: &'a http::Uri) -> Option<Self> {
        let (extension, rest) = uri.path().strip_prefix(EXTENSION_PREFIX)?.split_once('/')?;
        let file = rest.strip_prefix(BUNDLE_PREFIX)?;
        Some(Self {
            uri,
            extension,
            file,
        })
    }

    pub(super) fn names_a_plain_file(&self) -> bool {
        is_extension_id(self.extension) && !self.file.is_empty() && is_plain(self.uri.path())
    }

    pub(super) fn policy(&self) -> http::HeaderValue {
        let folder = self.folder();
        let source = folder.as_deref().unwrap_or(NO_SOURCE);
        let scoped = EXTENSION_POLICY.replace(OWN_SOURCE, source);
        http::HeaderValue::try_from(scoped).unwrap_or_else(|error| {
            log::warn!("request guard: the policy could not name its folder: {error}");
            http::HeaderValue::from_static(NOTHING_POLICY)
        })
    }

    fn folder(&self) -> Option<String> {
        let extension = self.extension;
        let host = self
            .uri
            .host()
            .filter(|host| validate_host_id(host).is_ok() && is_extension_id(extension))?;
        Some(format!(
            "crowbar://{host}{EXTENSION_PREFIX}{extension}/{BUNDLE_PREFIX}"
        ))
    }
}

fn is_plain(path: &str) -> bool {
    let lowered = path.to_ascii_lowercase();
    TRAVERSAL_MARKERS
        .iter()
        .all(|marker| !lowered.contains(marker))
}

fn is_extension_id(id: &str) -> bool {
    id.starts_with(|c: char| c.is_ascii_lowercase())
        && id
            .chars()
            .all(|c| c.is_ascii_lowercase() || c.is_ascii_digit() || c == '-')
}

#[cfg(test)]
mod tests {
    use super::*;

    const NO_FOLDER: &str = "default-src 'none'; script-src 'none'; style-src 'none' 'unsafe-inline'; img-src 'none' data: blob:; font-src 'none'; connect-src crowbar:; frame-src 'none'; form-action 'none'; base-uri 'none'";

    fn policy_of(uri: &str) -> Option<http::HeaderValue> {
        let uri: http::Uri = uri.parse().unwrap();
        Bundle::of(&uri).map(|bundle| bundle.policy())
    }

    #[test]
    fn the_fixed_policy_is_the_one_the_desktop_shell_sends() {
        assert_eq!(
            EXTENSION_POLICY,
            "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self'; connect-src crowbar:; frame-src 'none'; form-action 'none'; base-uri 'none'"
        );
    }

    #[test]
    fn a_bundle_answer_names_only_the_folder_of_its_own_extension() {
        let policy = policy_of("crowbar://host-1/v1/ext/git/ui/block.js").unwrap();

        assert_eq!(
            policy,
            "default-src 'none'; script-src crowbar://host-1/v1/ext/git/ui/; style-src crowbar://host-1/v1/ext/git/ui/ 'unsafe-inline'; img-src crowbar://host-1/v1/ext/git/ui/ data: blob:; font-src crowbar://host-1/v1/ext/git/ui/; connect-src crowbar:; frame-src 'none'; form-action 'none'; base-uri 'none'"
        );
        assert!(!policy.to_str().unwrap().contains("/v1/ext/draw/"));
    }

    #[test]
    fn only_bundle_paths_get_a_policy_and_a_name_that_cannot_be_a_source_stays_out() {
        const CASES: &[(&str, Option<&str>)] = &[
            ("crowbar://host-1/v1/spaces", None),
            ("crowbar://host-1/v1/ext/git/status", None),
            ("crowbar://host-1/v1/ext/a;b/ui/x", Some(NO_FOLDER)),
            ("crowbar://host-1/v1/ext/%67it/ui/x", Some(NO_FOLDER)),
            ("crowbar://localhost/v1/ext/git/ui/x", Some(NO_FOLDER)),
        ];
        for (uri, expected) in CASES {
            let policy = policy_of(uri);
            let text = policy.as_ref().map(|value| value.to_str().unwrap());
            assert_eq!(text, *expected, "{uri}");
        }
    }
}
