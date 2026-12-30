use panehost::BundleSource;
use webview::{ProtocolHandler, ProtocolRequest, ProtocolResponder, ProtocolResponse};

pub const URL: &str = "crowbar://local/proof";
const ORIGIN: &str = "crowbar://local/";
const PAGE: &str = include_str!("page.html");
const PAGE_PATH: &str = "proof";
const HTML: &str = "text/html";
const CONTENT_TYPE: &str = "content-type";
const OK: u16 = 200;
const NOT_FOUND: u16 = 404;

#[derive(Debug)]
pub struct Served<Bundle> {
    pub bundle: Bundle,
}

impl<Bundle: BundleSource> Served<Bundle> {
    fn answer(
        &self,
        uri: &str,
    ) -> ProtocolResponse {
        let path = uri.strip_prefix(ORIGIN).unwrap_or_default();
        if path == PAGE_PATH {
            return found(HTML, PAGE.into());
        }
        self.bundle.read(path).map_or_else(
            || ProtocolResponse {
                status: NOT_FOUND,
                headers: Vec::new(),
                body: Vec::new(),
            },
            |asset| found(asset.mime, asset.bytes),
        )
    }
}

fn found(
    mime: &str,
    body: Vec<u8>,
) -> ProtocolResponse {
    ProtocolResponse {
        status: OK,
        headers: vec![(CONTENT_TYPE.into(), mime.into())],
        body,
    }
}

impl<Bundle: BundleSource> ProtocolHandler for Served<Bundle> {
    fn handle(
        &self,
        request: ProtocolRequest,
        respond: ProtocolResponder,
    ) {
        respond(self.answer(&request.uri));
    }
}

#[cfg(test)]
mod tests {
    use panehost::BundleAsset;

    use super::*;

    struct OneFont;

    impl BundleSource for OneFont {
        fn read(
            &self,
            path: &str,
        ) -> Option<BundleAsset> {
            (path == "fonts/CalSansUI.woff2").then(|| BundleAsset {
                mime: "font/woff2",
                bytes: b"wOF2".to_vec(),
            })
        }
    }

    #[test]
    fn the_proof_is_served_beside_the_app_s_own_files() {
        type Case = (&'static str, u16, &'static [u8]);
        const CASES: [Case; 3] = [
            (URL, OK, PAGE.as_bytes()),
            ("crowbar://local/fonts/CalSansUI.woff2", OK, b"wOF2"),
            ("crowbar://local/nothing.js", NOT_FOUND, b""),
        ];
        let served = Served { bundle: OneFont };
        for (uri, status, body) in CASES {
            let answer = served.answer(uri);
            assert_eq!((answer.status, &*answer.body), (status, body), "{uri}");
        }
    }
}
