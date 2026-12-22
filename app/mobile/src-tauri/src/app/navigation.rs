use tauri::plugin::{Builder, TauriPlugin};
use tauri::{Manager, Runtime, Url};

use crate::app::navigation_decision::NavigationDecision;

const APP_SCHEMES: [&str; 5] = ["tauri", "crowbar", "asset", "ipc", "about"];
const EXTERNAL_SCHEMES: [&str; 4] = ["http", "https", "mailto", "tel"];
const APP_HOST: &str = "tauri.localhost";

pub(crate) fn classify(
    url: &Url,
    dev_url: Option<&Url>,
) -> NavigationDecision {
    if APP_SCHEMES.contains(&url.scheme()) || url.host_str() == Some(APP_HOST) {
        return NavigationDecision::Allow;
    }
    if dev_url.is_some_and(|dev| dev.origin() == url.origin()) {
        return NavigationDecision::Allow;
    }
    if EXTERNAL_SCHEMES.contains(&url.scheme()) {
        return NavigationDecision::OpenExternally;
    }
    NavigationDecision::Block
}

fn open_externally(url: &Url) {
    if let Err(error) = tauri_plugin_opener::open_url(url.as_str(), None::<&str>) {
        log::warn!("navigation: could not open {url} externally: {error}");
    }
}

fn guard(
    url: &Url,
    dev_url: Option<&Url>,
) -> bool {
    match classify(url, dev_url) {
        NavigationDecision::Allow => true,
        NavigationDecision::OpenExternally => {
            open_externally(url);
            false
        },
        NavigationDecision::Block => false,
    }
}

pub(crate) fn plugin<R: Runtime>() -> TauriPlugin<R> {
    Builder::<R, ()>::new("navigation-guard")
        .on_navigation(|webview, url| {
            let dev_url = webview.app_handle().config().build.dev_url.clone();
            guard(url, dev_url.as_ref())
        })
        .build()
}

#[cfg(test)]
mod tests {
    use super::*;
    use tauri::plugin::Plugin;
    use tauri::test::MockRuntime;

    const DEV: &str = "http://localhost:5173";

    #[test]
    fn classify_sorts_every_origin_into_stay_leave_or_block() {
        const CASES: &[(&str, bool, NavigationDecision)] = &[
            (
                "tauri://localhost/index.html",
                false,
                NavigationDecision::Allow,
            ),
            ("http://tauri.localhost/", false, NavigationDecision::Allow),
            ("crowbar://localhost/v0/x", false, NavigationDecision::Allow),
            ("http://localhost:5173/#/a", true, NavigationDecision::Allow),
            ("about:srcdoc", false, NavigationDecision::Allow),
            ("about:blank", false, NavigationDecision::Allow),
            (
                "https://example.com/a",
                true,
                NavigationDecision::OpenExternally,
            ),
            (
                "http://localhost:3000/",
                true,
                NavigationDecision::OpenExternally,
            ),
            ("mailto:a@b.c", false, NavigationDecision::OpenExternally),
            (
                "data:text/html,<script>alert(1)</script>",
                false,
                NavigationDecision::Block,
            ),
            (
                "blob:tauri://localhost/0b1c6a52-4f0e-4f43-9d8e-1f2a3b4c5d6e",
                false,
                NavigationDecision::Block,
            ),
            ("file:///etc/passwd", false, NavigationDecision::Block),
            ("javascript:alert(1)", false, NavigationDecision::Block),
        ];
        let dev = Url::parse(DEV).unwrap();
        for (target, with_dev, expected) in CASES {
            let url = Url::parse(target).unwrap();
            let actual = classify(&url, with_dev.then_some(&dev));
            assert_eq!(&actual, expected, "{target}");
        }
    }

    #[test]
    fn guard_lets_the_app_stay_and_refuses_everything_else() {
        const CASES: &[(&str, bool)] = &[
            ("crowbar://localhost/v0/x", true),
            ("file:///etc/passwd", false),
            ("javascript:alert(1)", false),
        ];
        for (target, stays) in CASES {
            let url = Url::parse(target).unwrap();
            assert_eq!(guard(&url, None), *stays, "{target}");
        }
    }

    #[test]
    fn the_plugin_is_named_for_its_capability() {
        let plugin = plugin::<MockRuntime>();
        assert_eq!(Plugin::<MockRuntime>::name(&plugin), "navigation-guard");
    }
}
