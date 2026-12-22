use webview::ProtocolResponse;

pub(crate) const HEADER: &str = "content-security-policy";

pub(crate) const EXTENSION_POLICY: &str = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self'; connect-src crowbar:; frame-src 'none'; form-action 'none'; base-uri 'none'";

pub(crate) fn secured(mut response: ProtocolResponse) -> ProtocolResponse {
    response
        .headers
        .retain(|(name, _)| !name.eq_ignore_ascii_case(HEADER));
    response
        .headers
        .push((HEADER.into(), EXTENSION_POLICY.into()));
    response
}

#[cfg(test)]
mod tests {
    use super::*;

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
            let secured = secured(response(sent));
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
