use std::sync::Arc;

use daemonapi::Call;
use serde::Deserialize;
use settings::{
    Change, DEVICE_ADDRESS, DEVICE_CONNECTIONS, DEVICE_CONNECTIONS_ERROR, DEVICE_LISTENING, Key,
    Value,
};

use crate::error::Result;
use crate::model::live::{Asked, Outcome};
use crate::store::settings_core::access::page::Page;
use crate::store::settings_core::devices::engine_target::EngineTarget;
use crate::store::settings_core::{SettingsCore, locked};

const ACCESS_PATH: &str = "/v1/access";
const FORBIDDEN: u16 = 403;
const ACCESS_VALUES: usize = 4;
const REFUSED_TITLE: &str = "Couldn't change device connections";
const NOT_THE_OWNER: &str =
    "Device connections can only be changed on the computer this instance runs on.";

#[derive(Debug, Deserialize)]
struct Access {
    enabled: bool,
    address: String,
    reachable: Vec<String>,
    #[serde(default)]
    error: String,
}

impl Access {
    fn listening(&self) -> String {
        if self.reachable.is_empty() {
            return self.address.clone();
        }
        self.reachable.join(", ")
    }

    fn values(&self) -> [(&'static str, Value); ACCESS_VALUES] {
        [
            (DEVICE_CONNECTIONS, Value::Bool(self.enabled)),
            (DEVICE_ADDRESS, Value::Text(self.address.clone())),
            (DEVICE_LISTENING, Value::Text(self.listening())),
            (DEVICE_CONNECTIONS_ERROR, Value::Text(self.error.clone())),
        ]
    }
}

impl SettingsCore {
    pub(crate) async fn read_access(
        &self,
        target: &EngineTarget,
    ) {
        if let Err(error) = self.ask_access(target).await {
            tracing::warn!(%error, "the device connections could not be read");
        }
    }

    pub(crate) async fn ask_access(
        &self,
        target: &EngineTarget,
    ) -> Result<()> {
        let data = target.client.send(Call::get(ACCESS_PATH)).await?;
        self.adopt_access(target, data);
        Ok(())
    }

    fn adopt_access(
        &self,
        target: &EngineTarget,
        data: serde_json::Value,
    ) {
        let access = match serde_json::from_value::<Access>(data) {
            Ok(access) => access,
            Err(error) => return tracing::warn!(%error, "the device connections do not parse"),
        };
        let read = access.values().map(|(key, value)| (key.to_owned(), value));
        let kept = self.keep(target, || locked(&self.values).extend(read));
        if kept.is_none() {
            return;
        }
        for (key, value) in access.values() {
            self.push(Change::Setting(Key::new(key), value));
        }
    }

    pub(crate) fn send_access(
        self: &Arc<Self>,
        target: EngineTarget,
        previous: Option<Value>,
    ) {
        let enabled = self.get(&Key::new(DEVICE_CONNECTIONS)) == Some(Value::Bool(true));
        let address = self
            .get(&Key::new(DEVICE_ADDRESS))
            .and_then(|value| value.as_text().map(str::to_owned))
            .unwrap_or_default();
        let body = serde_json::json!({"enabled": enabled, "address": address});
        let core = Arc::clone(self);
        self.handle
            .spawn(async move { core.put_access(&target, body, previous).await });
    }

    async fn put_access(
        &self,
        target: &EngineTarget,
        body: serde_json::Value,
        previous: Option<Value>,
    ) {
        match target.client.send(Call::put(ACCESS_PATH).json(body)).await {
            Ok(data) => self.adopt_access(target, data),
            Err(error) if error.answer_lost() => self.read_anew(target, Page::Access).await,
            Err(error) => {
                self.refuse_access(target, &error, previous);
                self.read_access(target).await;
            },
        }
    }

    fn refuse_access(
        &self,
        target: &EngineTarget,
        error: &daemonapi::Error,
        previous: Option<Value>,
    ) {
        tracing::warn!(%error, "the device connections were not changed");
        self.put_back(target, previous);
        let refused = Outcome::Refused {
            title: REFUSED_TITLE.to_owned(),
            reason: reason_of(error),
        };
        let asked = Asked::Setting(Key::new(DEVICE_CONNECTIONS));
        self.answer_from(target, asked, refused);
    }

    fn put_back(
        &self,
        target: &EngineTarget,
        previous: Option<Value>,
    ) {
        let kept = self.keep(target, || {
            self.restore(DEVICE_CONNECTIONS, previous.clone());
        });
        if kept.is_some() {
            let back = previous.unwrap_or(Value::Bool(false));
            self.push(Change::Setting(Key::new(DEVICE_CONNECTIONS), back));
        }
    }
}

fn reason_of(error: &daemonapi::Error) -> String {
    match error {
        daemonapi::Error::Refused { status, .. } if *status == FORBIDDEN => {
            NOT_THE_OWNER.to_owned()
        },
        daemonapi::Error::Refused { message, .. } => message.clone(),
        other => other.to_string(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::SettingsRig;

    const OFF: (&str, &str, &str) = (
        "GET",
        ACCESS_PATH,
        r#"{"enabled":false,"address":"0.0.0.0:3737","reachable":[],"fingerprint":"f"}"#,
    );
    const ON: (&str, &str, &str) = (
        "PUT",
        ACCESS_PATH,
        r#"{"enabled":true,"address":"0.0.0.0:3737","reachable":["192.168.1.4:3737","10.0.0.2:3737"],"fingerprint":"f"}"#,
    );

    #[tokio::test]
    async fn turning_connections_on_sends_the_address_and_shows_where_devices_reach_it() {
        let rig = SettingsRig::open(&[OFF, ON]);
        rig.called(ACCESS_PATH).await;
        let read = Change::Setting(Key::new(DEVICE_ADDRESS), Value::Text("0.0.0.0:3737".into()));
        rig.changes_until(|all| all.contains(&read)).await;
        rig.core
            .set(&Key::new(DEVICE_CONNECTIONS), Value::Bool(true));
        let listening = Change::Setting(
            Key::new(DEVICE_LISTENING),
            Value::Text("192.168.1.4:3737, 10.0.0.2:3737".into()),
        );
        rig.changes_until(|all| all.contains(&listening)).await;
        let put = rig
            .daemon
            .seen()
            .into_iter()
            .find(|seen| seen.method == "PUT");
        let body = put.and_then(|seen| seen.body);
        assert_eq!(
            body,
            Some(serde_json::json!({"enabled": true, "address": "0.0.0.0:3737"}))
        );
    }

    const CASES: [(&str, &str); 2] = [
        (
            r#"{"enabled":false,"address":"0.0.0.0:3737","reachable":[],"error":"port taken"}"#,
            "port taken",
        ),
        (OFF.2, ""),
    ];

    async fn says(
        answer: &'static str,
        reason: &str,
    ) {
        let rig = SettingsRig::open(&[("GET", ACCESS_PATH, answer)]);
        let said = Change::Setting(
            Key::new(DEVICE_CONNECTIONS_ERROR),
            Value::Text(reason.into()),
        );
        rig.changes_until(|all| all.contains(&said)).await;
    }

    async fn run_all() {
        for (answer, reason) in CASES {
            says(answer, reason).await;
        }
    }

    #[tokio::test]
    async fn why_nothing_listens_is_kept_as_the_engine_says_it() {
        run_all().await;
    }

    #[tokio::test]
    async fn a_refused_change_moves_the_switch_back_and_says_why_in_develop_s_words() {
        let rig = SettingsRig::open(&[OFF]);
        rig.daemon.answer(
            ("PUT", ACCESS_PATH),
            FORBIDDEN,
            r#"{"success":false,"error":"device connections can only be changed from this computer"}"#,
        );
        let read = Change::Setting(Key::new(DEVICE_ADDRESS), Value::Text("0.0.0.0:3737".into()));
        rig.changes_until(|all| all.contains(&read)).await;
        rig.core
            .set(&Key::new(DEVICE_CONNECTIONS), Value::Bool(true));
        let back = Change::Setting(Key::new(DEVICE_CONNECTIONS), Value::Bool(false));
        rig.changes_until(|all| all.contains(&back)).await;
        assert_eq!(
            rig.core.get(&Key::new(DEVICE_CONNECTIONS)),
            Some(Value::Bool(false))
        );
        let refused = Outcome::Refused {
            title: REFUSED_TITLE.to_owned(),
            reason: NOT_THE_OWNER.to_owned(),
        };
        let asked = Asked::Setting(Key::new(DEVICE_CONNECTIONS));
        assert_eq!(*locked(&rig.told), [refused.answering(asked)]);
    }
}
