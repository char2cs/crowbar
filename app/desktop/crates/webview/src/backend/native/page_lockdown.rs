use protocol::ExtensionId;
use wry::{NewWindowResponse, WebViewBuilder};

use crate::hosted_page::view::{Config, Kind};

const BUNDLES: &str = "/panes/ext/";

pub(crate) fn locked_to_bundle<'a>(
    builder: WebViewBuilder<'a>,
    config: &Config,
) -> WebViewBuilder<'a> {
    let Kind::Extension { extension, .. } = &config.kind else {
        return builder;
    };
    let bundle = bundle_prefix(&config.url, extension);
    builder
        .with_navigation_handler(move |url| within(&bundle, &url))
        .with_new_window_req_handler(|_, _| NewWindowResponse::Deny)
}

fn within(
    bundle: &str,
    url: &str,
) -> bool {
    url.starts_with(bundle)
}

fn bundle_prefix(
    url: &str,
    extension: &ExtensionId,
) -> String {
    let origin = url.split_once(BUNDLES).map_or(url, |(origin, _)| origin);
    format!("{origin}{BUNDLES}{extension}/")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_prefix_is_the_page_origin_and_its_own_bundle_folder() {
        let git = ExtensionId::new("git").unwrap();
        let cases = [
            (
                "crowbar://local/panes/ext/git/ui/index.html#review",
                "crowbar://local/panes/ext/git/",
            ),
            (
                "crowbar://build-box/panes/ext/git/index.html",
                "crowbar://build-box/panes/ext/git/",
            ),
        ];
        for (url, want) in cases {
            assert_eq!(bundle_prefix(url, &git), want, "{url}");
        }
    }

    #[test]
    fn only_urls_inside_the_bundle_folder_share_the_prefix() {
        let git = ExtensionId::new("git").unwrap();
        let prefix = bundle_prefix("crowbar://local/panes/ext/git/ui/index.html", &git);
        let cases = [
            ("crowbar://local/panes/ext/git/ui/index.html#x", true),
            ("crowbar://local/panes/ext/gitx/index.html", false),
            ("crowbar://local/panes/ext/draw/index.html", false),
            ("crowbar://other/panes/ext/git/index.html", false),
            ("https://example.com/", false),
        ];
        for (url, stays) in cases {
            assert_eq!(within(&prefix, url), stays, "{url}");
        }
    }
}
