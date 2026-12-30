#[cfg(any(target_os = "macos", target_os = "linux"))]
mod desktop;
#[cfg(any(target_os = "macos", target_os = "linux"))]
pub(crate) mod file_manager;
#[cfg(any(target_os = "macos", target_os = "linux"))]
mod launch;

use crate::error::Error;
use crate::intent::link_target::{LinkTarget, classify};
#[cfg(target_os = "ios")]
use crate::ios::open;
#[cfg(any(target_os = "macos", target_os = "linux"))]
use crate::platform::launch::open;

pub fn open_external(link: &str) -> Result<(), Error> {
    if classify(link, None) != LinkTarget::SystemBrowser {
        return Err(refused(link));
    }
    open(link)
}

fn refused(link: &str) -> Error {
    Error::Refused {
        target: link.to_owned(),
        reason: "only web, mail and phone links leave the app",
    }
}

fn hand_to_browser(link: &str) {
    if let Err(error) = open_external(link) {
        tracing::warn!(%error, "a link could not be opened in the system browser");
    }
}

pub fn follow_link(
    link: &str,
    dev_origin: Option<&str>,
) -> bool {
    match classify(link, dev_origin) {
        LinkTarget::InApp => true,
        LinkTarget::SystemBrowser => {
            hand_to_browser(link);
            false
        },
        LinkTarget::Refuse => false,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_web_mail_and_phone_links_may_leave_the_app() {
        const CASES: &[&str] = &[
            "file:///etc/passwd",
            "javascript:alert(1)",
            "crowbar://x",
            "--help",
            "",
        ];
        for link in CASES {
            assert!(
                matches!(open_external(link), Err(Error::Refused { .. })),
                "{link}"
            );
        }
    }

    #[test]
    fn a_view_keeps_app_pages_and_never_follows_refused_links() {
        const CASES: &[(&str, bool)] = &[
            ("crowbar://core/panes/core/chat/index.html", true),
            ("file:///etc/passwd", false),
            ("javascript:alert(1)", false),
            ("data:text/html,x", false),
        ];
        for (link, followed) in CASES {
            assert_eq!(follow_link(link, None), *followed, "{link}");
        }
    }
}
