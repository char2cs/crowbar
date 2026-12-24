use serde::Serialize;

use crate::daemon::backend::ConnectionNotice;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "kebab-case")]
pub(crate) enum Backend {
    Connected,
    Unreached,
}

impl Backend {
    pub(crate) fn of(notice: &ConnectionNotice) -> Self {
        if notice.sees_a_connection() {
            return Self::Connected;
        }
        Self::Unreached
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::daemon::backend::BackendStatus;

    #[test]
    fn the_app_reports_a_connection_only_while_the_last_status_followed_is_connected() {
        use BackendStatus::{Connected, Disconnected};
        let mut notice = ConnectionNotice::default();
        let mut reported = vec![Backend::of(&notice)];
        for status in [Disconnected, Connected, Disconnected] {
            notice.follow((status, None));
            reported.push(Backend::of(&notice));
        }
        let text = serde_json::to_string(&reported).unwrap();
        assert_eq!(text, r#"["unreached","unreached","connected","unreached"]"#);
    }
}
