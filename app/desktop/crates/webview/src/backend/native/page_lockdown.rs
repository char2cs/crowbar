use wry::{NewWindowResponse, WebViewBuilder};

use crate::hosted_page::view::Config;

pub(crate) fn locked_to_bundle<'a>(
    builder: WebViewBuilder<'a>,
    config: &Config,
) -> WebViewBuilder<'a> {
    let Some(rule) = navigation_rule(config) else {
        return builder;
    };
    builder
        .with_navigation_handler(move |url| rule(&url))
        .with_new_window_req_handler(|_, _| NewWindowResponse::Deny)
}

fn navigation_rule(config: &Config) -> Option<impl Fn(&str) -> bool + use<>> {
    let bundle = config.kind.bundle()?;
    Some(move |url: &str| url.starts_with(&bundle))
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use protocol::{ExtensionId, HostId};

    use super::*;
    use crate::hosted_page::view::{Bounds, Kind, Visibility};

    const UNIT: Bounds = Bounds {
        x: 0.0,
        y: 0.0,
        width: 1.0,
        height: 1.0,
    };

    const CASES: [(&str, bool); 8] = [
        ("crowbar://local/panes/ext/git/index.html#review", true),
        ("crowbar://local/panes/ext/git/assets/a.js", true),
        ("crowbar://local/panes/ext/gitx/index.html", false),
        ("crowbar://local/panes/ext/draw/index.html", false),
        ("crowbar://other/panes/ext/git/index.html", false),
        ("crowbar://local/panes/core/index.html", false),
        ("https://example.com/", false),
        ("about:blank", false),
    ];

    fn blank(kind: Kind) -> Config {
        Config {
            url: "about:blank".into(),
            bounds: UNIT,
            kind,
            visibility: Visibility::Hidden,
            background: None,
            initialization_script: None,
            on_ipc: Arc::new(|_| {}),
            on_page: None,
        }
    }

    #[test]
    fn a_view_born_blank_may_load_its_own_bundle_and_nothing_else() {
        let config = blank(Kind::Extension {
            scheme: "crowbar".into(),
            host: HostId::new("local").unwrap(),
            extension: ExtensionId::new("git").unwrap(),
            install: String::new(),
        });
        let rule = navigation_rule(&config).unwrap();
        for (url, stays) in CASES {
            assert_eq!(rule(url), stays, "{url}");
        }
    }

    #[test]
    fn a_core_or_browser_view_is_not_locked() {
        for kind in [Kind::Core, Kind::Browser] {
            assert!(navigation_rule(&blank(kind.clone())).is_none(), "{kind:?}");
        }
    }
}
