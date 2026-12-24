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
    fn the_app_reports_the_connection_its_notice_has_followed() {
        let mut notice = ConnectionNotice::default();
        assert_eq!(Backend::of(&notice), Backend::Unreached);
        notice.follow((BackendStatus::Connected, None));
        assert_eq!(Backend::of(&notice), Backend::Connected);
        let text = serde_json::to_string(&Backend::Connected).unwrap();
        assert_eq!(text, r#""connected""#);
    }
}
