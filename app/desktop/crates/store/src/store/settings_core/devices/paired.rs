use std::sync::Arc;

use daemonapi::Call;
use settings::{Change, DEVICE_RECORDS};

use crate::error::Result;
use crate::model::live::{Asked, Outcome};
use crate::store::settings_core::access::page::Page;
use crate::store::settings_core::devices::device::{Device, still_paired};
use crate::store::settings_core::devices::engine_target::EngineTarget;
use crate::store::settings_core::{Loadable, SettingsCore, locked};

const CLIENTS_PATH: &str = "/v1/clients";

pub(crate) async fn paired(client: &daemonapi::Client) -> Result<Vec<Device>> {
    let listed = client.read::<Vec<Device>>(CLIENTS_PATH).await?;
    Ok(still_paired(listed))
}

impl SettingsCore {
    pub(crate) async fn read_devices(
        &self,
        target: &EngineTarget,
    ) {
        let next = Loadable::listed(paired(&target.client).await, "paired devices");
        let kept = self.keep(target, || *locked(&self.devices) = next);
        if kept.is_some() {
            self.push(Change::Records(DEVICE_RECORDS.to_owned()));
        }
    }

    pub(crate) fn reread_devices(self: &Arc<Self>) {
        let Some(target) = self.engine_target() else {
            return;
        };
        let core = Arc::clone(self);
        self.handle
            .spawn(async move { core.read_devices(&target).await });
    }

    pub(crate) fn revoke_device(
        self: &Arc<Self>,
        id: &str,
    ) {
        let Some(target) = self.engine_target() else {
            return;
        };
        self.handle
            .spawn(Arc::clone(self).revoke_then_list(target, id.to_owned()));
    }

    async fn revoke_then_list(
        self: Arc<Self>,
        target: EngineTarget,
        id: String,
    ) {
        let path = format!("{CLIENTS_PATH}/{id}");
        match target.client.send(Call::delete(path)).await {
            Ok(_) => {},
            Err(error) if error.answer_lost() => {
                return self.read_anew(&target, Page::Devices).await;
            },
            Err(error) => self.revoke_failed((&target, &id), error),
        }
        self.read_devices(&target).await;
    }

    fn revoke_failed(
        &self,
        (target, id): (&EngineTarget, &str),
        error: daemonapi::Error,
    ) {
        tracing::warn!(%error, "a device could not be revoked");
        let failed = Outcome::Failed(crate::Error::Daemon(error).reason());
        self.answer_from(target, Asked::record(DEVICE_RECORDS, id), failed);
    }
}

#[cfg(test)]
mod tests {
    use settings::{RecordCommand, Records};

    use super::*;
    use crate::store::settings_core::devices::device::REVOKE_DEVICE;
    use crate::test_support::SettingsRig;

    const CLIENTS: (&str, &str, &str) = (
        "GET",
        CLIENTS_PATH,
        r#"[
            {"id":"old","name":"Old phone","pairedAt":"2026-01-02T12:00:00Z","lastSeen":"0001-01-01T00:00:00Z"},
            {"id":"gone","name":"Gone","pairedAt":"2026-05-01T12:00:00Z","lastSeen":"2026-05-01T12:00:00Z","revokedAt":"2026-06-01T12:00:00Z"},
            {"id":"new","name":"Pixel","pairedAt":"2026-11-20T12:00:00Z","lastSeen":"2026-11-25T12:00:00Z"}
        ]"#,
    );

    fn devices_listed(changes: &[Change]) -> bool {
        changes.contains(&Change::Records(DEVICE_RECORDS.to_owned()))
    }

    fn shown(rig: &SettingsRig) -> Vec<(String, String)> {
        let Records::Ready(records) = rig.core.records(DEVICE_RECORDS) else {
            return Vec::new();
        };
        records
            .iter()
            .map(|record| {
                let line = record.lines().first().map(|line| line.text().to_owned());
                (record.title().to_owned(), line.unwrap_or_default())
            })
            .collect()
    }

    #[tokio::test]
    async fn paired_devices_are_listed_newest_first_without_the_revoked_ones() {
        let rig = SettingsRig::open(&[CLIENTS]);
        rig.changes_until(devices_listed).await;
        assert_eq!(
            shown(&rig),
            [
                (
                    "Pixel".to_owned(),
                    "Paired Nov 20, 2026 \u{b7} Last seen Nov 25, 2026".to_owned()
                ),
                ("Old phone".to_owned(), "Paired Jan 2, 2026".to_owned()),
            ]
        );
    }

    #[tokio::test]
    async fn revoking_a_device_tells_the_daemon_lists_again_and_names_a_refusal() {
        let rig = SettingsRig::open(&[CLIENTS, ("DELETE", "/v1/clients/new", "{}")]);
        rig.changes_until(devices_listed).await;
        let run = RecordCommand::Run {
            action: REVOKE_DEVICE.to_owned(),
        };
        assert!(rig.core.apply(DEVICE_RECORDS, "new", run).is_ok());
        rig.called("/v1/clients/new").await;
        rig.changes_until(devices_listed).await;
        let lists = rig
            .daemon
            .seen()
            .iter()
            .filter(|seen| seen.path == CLIENTS_PATH)
            .count();
        assert_eq!(lists, 2, "listed on open and again after the revoke");
        let refusal = r#"{"success":false,"error":"disk"}"#;
        rig.daemon
            .answer(("DELETE", "/v1/clients/new"), 500, refusal);
        rig.core.revoke_device("new");
        rig.changes_until(devices_listed).await;
        let failed = Outcome::Failed("disk".to_owned());
        let asked = Asked::record(DEVICE_RECORDS, "new");
        assert_eq!(*locked(&rig.told), [failed.answering(asked)]);
    }
}
