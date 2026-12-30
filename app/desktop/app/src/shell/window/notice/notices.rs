use protocol::PaneId;
use ui::{ToastContent, ToastKind, ToastLifetime};

const PANE_KEY_PREFIX: &str = "pane:";

pub(crate) fn pane_toast_key(
    pane: &PaneId,
    key: &str,
) -> String {
    format!("{PANE_KEY_PREFIX}{pane}:{key}")
}

pub(crate) fn pane_of_toast_key(key: &str) -> Option<&str> {
    let rest = key.strip_prefix(PANE_KEY_PREFIX)?;
    rest.split_once(':').map(|(pane, _)| pane)
}

pub(crate) fn failure_notice(
    title: String,
    reason: String,
) -> (String, (ToastContent, ToastLifetime)) {
    let key = format!("failed:{title}");
    let content = ToastContent::new(ToastKind::Error, reason).titled(title);
    (key, (content, ToastLifetime::Auto))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_failure_is_titled_for_its_command_and_keyed_so_different_ones_stack() {
        let (key, (content, lifetime)) = failure_notice("Paste failed".into(), "busy".into());
        assert_eq!(
            content,
            ToastContent::new(ToastKind::Error, "busy").titled("Paste failed")
        );
        assert_eq!(lifetime, ToastLifetime::Auto);
        let (other, _) = failure_notice("Rename failed".into(), "busy".into());
        assert_ne!(key, other);
    }

    #[test]
    fn a_pane_toast_key_names_its_pane() {
        let pane = PaneId::new("p1").unwrap();
        let key = pane_toast_key(&pane, "Save: the file");
        assert_eq!(pane_of_toast_key(&key), Some("p1"));
        assert_eq!(pane_of_toast_key("daemon"), None, "a shell notice");
    }
}
