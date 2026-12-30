use std::time::Duration;

use chrono::{DateTime, Utc};
use serde::Deserialize;

use crate::store::pair::pairing::local_dates;

const CODE_GROUP: usize = 3;

#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Offer {
    pub code: String,
    #[serde(rename = "expiresAt")]
    pub until: String,
    pub addresses: Vec<String>,
    #[serde(rename = "serverFingerprint")]
    pub fingerprint: String,
    #[serde(default)]
    pub link: String,
    #[serde(default)]
    pub picture: Vec<String>,
}

impl Offer {
    pub(crate) fn lasts(
        &self,
        now: DateTime<Utc>,
    ) -> Option<Duration> {
        let end = DateTime::parse_from_rfc3339(&self.until).ok()?;
        Some((end.with_timezone(&Utc) - now).to_std().unwrap_or_default())
    }

    pub(crate) fn shown(self) -> Self {
        let split = self.code.len().min(CODE_GROUP);
        let (head, tail) = self.code.split_at(split);
        Self {
            code: format!("{head} {tail}"),
            until: local_dates::time(&self.until).unwrap_or_else(|| self.until.clone()),
            ..self
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_daemon_s_code_is_grouped_in_threes_and_its_expiry_kept_when_unreadable() {
        let minted = serde_json::json!({
            "code": "123456",
            "serverFingerprint": "SHA256:ab",
            "addresses": [],
            "expiresAt": "soon",
        });
        let offer = serde_json::from_value::<Offer>(minted).unwrap().shown();
        assert_eq!(
            (offer.code.as_str(), offer.until.as_str()),
            ("123 456", "soon")
        );
    }

    #[test]
    fn a_picture_comes_with_a_newer_daemon_and_none_with_an_older_one() {
        let older = serde_json::json!({
            "code": "123456",
            "serverFingerprint": "SHA256:ab",
            "addresses": [],
            "expiresAt": "soon",
        });
        let mut newer = older.clone();
        newer["link"] = "crowbar://pair?c=123456".into();
        newer["picture"] = serde_json::json!(["10", "01"]);
        let offers = [older, newer].map(|answer| serde_json::from_value::<Offer>(answer).unwrap());
        let drawn = offers.map(|offer| (offer.link, offer.picture));
        assert_eq!(drawn[0], (String::new(), Vec::new()));
        assert_eq!(
            drawn[1],
            (
                "crowbar://pair?c=123456".to_owned(),
                vec!["10".to_owned(), "01".to_owned()]
            )
        );
    }

    fn lasting(until: &str) -> Offer {
        let minted = serde_json::json!({
            "code": "123456",
            "serverFingerprint": "SHA256:ab",
            "addresses": [],
            "expiresAt": until,
        });
        serde_json::from_value(minted).unwrap()
    }

    #[test]
    fn a_code_lasts_until_its_expiry_and_no_longer() {
        let now = "2026-11-26T01:10:00Z".parse::<DateTime<Utc>>().unwrap();
        let cases = [
            ("2026-11-26T01:15:00Z", Some(Duration::from_secs(300))),
            ("2026-11-26T01:05:00Z", Some(Duration::ZERO)),
            ("soon", None),
        ];
        for (until, want) in cases {
            let offer = lasting(until);
            assert_eq!(offer.lasts(now), want, "{until}");
        }
    }
}
