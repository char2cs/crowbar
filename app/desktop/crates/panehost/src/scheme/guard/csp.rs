use protocol::{ExtensionId, HostId, PaneOrigin};
use webview::ProtocolResponse;

pub(crate) const HEADER: &str = "content-security-policy";

pub(crate) const EXTENSION_POLICY: &str = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self'; connect-src crowbar:; frame-src 'none'; form-action 'none'; base-uri 'none'";

const SAME_ORIGIN: &str = "'self'";

pub(crate) fn bundle_policy(
    scheme: &str,
    origin: &PaneOrigin,
    (host, extension): (&HostId, &ExtensionId),
) -> String {
    match origin {
        PaneOrigin::Core => {
            let folder = format!("{scheme}://{host}/panes/ext/{extension}/");
            EXTENSION_POLICY.replace(SAME_ORIGIN, &folder)
        },
        PaneOrigin::Extension(_) => EXTENSION_POLICY.to_owned(),
    }
}

pub(crate) fn secured(
    mut response: ProtocolResponse,
    policy: String,
) -> ProtocolResponse {
    response
        .headers
        .retain(|(name, _)| !name.eq_ignore_ascii_case(HEADER));
    response.headers.push((HEADER.into(), policy));
    response
}

#[cfg(test)]
mod tests {
    use super::*;

    const GIT_BLOCK_POLICY: &str = "default-src 'none'; script-src crowbar://build-box/panes/ext/git/; style-src crowbar://build-box/panes/ext/git/ 'unsafe-inline'; img-src crowbar://build-box/panes/ext/git/ data: blob:; font-src crowbar://build-box/panes/ext/git/; connect-src crowbar:; frame-src 'none'; form-action 'none'; base-uri 'none'";

    fn policy_for(origin: &PaneOrigin) -> String {
        let host = HostId::new("build-box").unwrap();
        let extension = ExtensionId::new("git").unwrap();
        bundle_policy("crowbar", origin, (&host, &extension))
    }

    #[test]
    fn a_block_frame_is_held_to_the_folder_of_its_extension_and_a_pane_is_unchanged() {
        assert_eq!(policy_for(&PaneOrigin::Core), GIT_BLOCK_POLICY);
        let pane = PaneOrigin::Extension(ExtensionId::new("git").unwrap());
        assert_eq!(policy_for(&pane), EXTENSION_POLICY);
    }

    fn response(headers: Vec<(String, String)>) -> ProtocolResponse {
        ProtocolResponse {
            status: 200,
            headers,
            body: b"x".to_vec(),
        }
    }

    #[test]
    fn the_policy_is_the_fixed_string_of_the_permissions_page() {
        assert_eq!(
            EXTENSION_POLICY,
            "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self'; connect-src crowbar:; frame-src 'none'; form-action 'none'; base-uri 'none'"
        );
    }

    #[test]
    fn a_secured_response_carries_exactly_one_policy_whatever_the_bundle_sent() {
        let cases = [
            ("none sent", vec![]),
            (
                "a weaker one sent",
                vec![("Content-Security-Policy".into(), "default-src *".into())],
            ),
        ];
        for (name, sent) in cases {
            let secured = secured(response(sent), EXTENSION_POLICY.to_owned());
            let policies: Vec<&str> = secured
                .headers
                .iter()
                .filter(|(header, _)| header == HEADER)
                .map(|(_, value)| value.as_str())
                .collect();
            assert_eq!(policies, [EXTENSION_POLICY], "{name}");
            assert_eq!(secured.headers.len(), 1, "{name}: nothing else touched");
            assert_eq!(
                (secured.status, secured.body),
                (200, b"x".to_vec()),
                "{name}"
            );
        }
    }
}
