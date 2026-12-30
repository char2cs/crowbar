use crate::extensions::declaration::permissions::grant_state::GrantState;
use crate::extensions::declaration::permissions::grant_view::GrantView;
use crate::extensions::declaration::views::settings_page::record_view::RecordView;
use crate::extensions::declaration::views::settings_page::staged_view::StagedView;
use crate::extensions::invocation::commands::dispatch::command::Command;
use crate::extensions::runtime::lifecycle::registry::Registry;
use crate::extensions::runtime::lifecycle::state::desired::Desired;
use crate::extensions::runtime::lifecycle::state::held_setting::HeldSetting;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;
use crate::extensions::runtime::lifecycle::undo::Undo;

impl Registry {
    pub(crate) fn flip(
        &mut self,
        command: &Command,
    ) -> Option<Undo> {
        if let Some(id) = command.extension() {
            self.failures.remove(id);
            self.outdated.remove(id);
        }
        match command {
            Command::Enable { extension, .. } => self.switch_on(extension),
            Command::Disable(id) => self.set_desired(id, Desired::Disabled),
            Command::Uninstall(id) => self.set_desired(id, Desired::Uninstalling),
            Command::Restart(id) => self.set_run(id, RunState::Idle),
            Command::Accept { extension, .. } => self.take_update(extension),
            Command::PutSetting { key, value, space } => {
                let next = HeldSetting::chosen(value.clone());
                Some(self.swap_setting((key, space.as_deref()), Some(next)))
            },
        }
    }

    pub(crate) fn fail(
        &mut self,
        command: &Command,
        (undo, reason): (Option<Undo>, String),
    ) {
        if let Some(Undo::Update {
            id,
            version,
            mut staged,
        }) = undo
        {
            staged.refused = Some(reason);
            self.put_update(&id, (version, staged));
            return;
        }
        if let Some(undo) = undo {
            self.reverse(undo);
        }
        if let Some(id) = command.extension() {
            self.failures.insert(id.to_owned(), reason);
        }
    }

    fn take_update(
        &mut self,
        id: &str,
    ) -> Option<Undo> {
        let record = self.records.iter_mut().find(|record| record.id == id)?;
        let staged = Box::new(record.staged.take()?);
        Some(Undo::Update {
            id: id.to_owned(),
            version: std::mem::take(&mut record.staged_version),
            staged,
        })
    }

    fn put_update(
        &mut self,
        id: &str,
        (version, staged): (String, Box<StagedView>),
    ) {
        let same = |record: &&mut RecordView| {
            record.id == id && [version.as_str(), ""].contains(&record.staged_version.as_str())
        };
        let Some(record) = self.records.iter_mut().find(same) else {
            return;
        };
        record.staged_version = version;
        match record.staged.as_mut() {
            Some(read) => read.refused = staged.refused,
            None => record.staged = Some(*staged),
        }
    }

    fn set_desired(
        &mut self,
        id: &str,
        next: Desired,
    ) -> Option<Undo> {
        let record = self.records.iter_mut().find(|record| record.id == id)?;
        let prior = std::mem::replace(&mut record.desired, next);
        Some(Undo::Desired {
            id: id.to_owned(),
            prior,
        })
    }

    fn set_run(
        &mut self,
        id: &str,
        next: RunState,
    ) -> Option<Undo> {
        let record = self.records.iter_mut().find(|record| record.id == id)?;
        let prior = std::mem::replace(&mut record.state, next);
        Some(Undo::Run {
            id: id.to_owned(),
            prior,
        })
    }

    fn switch_on(
        &mut self,
        id: &str,
    ) -> Option<Undo> {
        let Some(Undo::Desired { id, prior }) = self.set_desired(id, Desired::Enabled) else {
            return None;
        };
        let of_it = |grant: &&mut GrantView| grant.extension == id;
        let held = self.grants.iter_mut().filter(of_it);
        let grants = held.map(approved).collect();
        Some(Undo::Switched { id, prior, grants })
    }

    fn switch_back(
        &mut self,
        (id, prior): (&str, Desired),
        grants: Vec<GrantView>,
    ) -> Option<Undo> {
        self.grants.retain(|grant| grant.extension != id);
        self.grants.extend(grants);
        self.set_desired(id, prior)
    }

    fn swap_setting(
        &mut self,
        (key, space): (&str, Option<&str>),
        next: Option<HeldSetting>,
    ) -> Undo {
        let slot = (key.to_owned(), space.map(str::to_owned));
        let prior = self.settings.swap(slot, next);
        Undo::Setting {
            key: key.to_owned(),
            space: space.map(str::to_owned),
            prior,
        }
    }

    fn reverse(
        &mut self,
        undo: Undo,
    ) -> Option<Undo> {
        match undo {
            Undo::Desired { id, prior } => self.set_desired(&id, prior),
            Undo::Run { id, prior } => self.set_run(&id, prior),
            Undo::Switched { id, prior, grants } => self.switch_back((&id, prior), grants),
            Undo::Setting { key, space, prior } => {
                Some(self.swap_setting((&key, space.as_deref()), prior))
            },
            Undo::Update {
                id,
                version,
                staged,
            } => {
                self.put_update(&id, (version, staged));
                None
            },
        }
    }
}

fn approved(grant: &mut GrantView) -> GrantView {
    let before = grant.clone();
    grant.state = GrantState::Approved;
    before
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;
    use crate::extensions::declaration::views::placement::contributions_view::ContributionsView;
    use crate::extensions::declaration::views::settings_page::safe_mode_view::SafeModeView;
    use crate::extensions::runtime::follow::handshake::snapshot::Snapshot;
    use crate::extensions::runtime::lifecycle::state::waiting_update::WaitingUpdate;

    fn loaded() -> Registry {
        let records = r#"[{"id":"dw","desired":"disabled","state":"off"}]"#;
        let grants = r#"[{"extension":"dw","capability":"c","state":"needs-approval"}]"#;
        let mut registry = Registry::default();
        let contributions: ContributionsView = serde_json::from_str("{}").unwrap();
        registry.load(Snapshot {
            contributions,
            records: serde_json::from_str(records).unwrap(),
            grants: serde_json::from_str(grants).unwrap(),
            safe_mode: SafeModeView::default(),
            settings: Vec::new(),
        });
        registry
    }

    fn put() -> Command {
        Command::PutSetting {
            key: "dw.k".to_owned(),
            value: json!(1),
            space: None,
        }
    }

    fn waiting() -> Registry {
        let mut registry = loaded();
        registry.records[0].staged_version = "2".to_owned();
        registry.records[0].staged = Some(StagedView::default());
        registry
    }

    fn reviewable(
        version: &str,
        refused: Option<&str>,
    ) -> WaitingUpdate {
        WaitingUpdate::Reviewable {
            version: version.to_owned(),
            refused: refused.map(str::to_owned),
        }
    }

    fn update(registry: &Registry) -> (WaitingUpdate, Option<String>) {
        let row = registry.rows().remove(0);
        (row.update, row.last_error)
    }

    fn accepting_drops_the_waiting_line_at_once_and_a_refusal_returns_it_with_the_reason() {
        let accept = Command::Accept {
            extension: "dw".to_owned(),
            reviewed: String::new(),
        };
        let mut registry = waiting();
        let desired = registry.rows()[0].desired;
        let undo = registry.flip(&accept);
        assert_eq!(update(&registry), (WaitingUpdate::Absent, None));
        assert_eq!(registry.rows()[0].desired, desired);
        registry.fail(&accept, (undo, "no disk".to_owned()));
        let refused = reviewable("2", Some("no disk"));
        assert_eq!(update(&registry), (refused, None));
        assert_eq!(loaded().flip(&accept), None);
    }

    fn a_refusal_keeps_its_reason_when_the_same_update_was_read_meanwhile() {
        let accept = Command::Accept {
            extension: "dw".to_owned(),
            reviewed: String::new(),
        };
        let mut registry = waiting();
        let undo = registry.flip(&accept);
        registry.records[0].staged_version = "2".to_owned();
        registry.records[0].staged = Some(StagedView::default());
        registry.fail(&accept, (undo, "no".to_owned()));
        assert_eq!(update(&registry).0, reviewable("2", Some("no")));
    }

    fn a_refusal_never_puts_an_older_update_over_one_read_meanwhile() {
        let accept = Command::Accept {
            extension: "dw".to_owned(),
            reviewed: String::new(),
        };
        let mut registry = waiting();
        let undo = registry.flip(&accept);
        registry.records[0].staged_version = "3".to_owned();
        registry.records[0].staged = Some(StagedView::default());
        registry.fail(&accept, (undo, "no".to_owned()));
        assert_eq!(registry.records[0].staged_version, "3");
        assert_eq!(update(&registry).0, reviewable("3", None));
    }

    fn turning_on_shows_every_permission_approved_and_a_refusal_takes_them_back() {
        let enable = Command::Enable {
            extension: "dw".to_owned(),
            reviewed: String::new(),
        };
        let mut registry = loaded();
        let undo = registry.flip(&enable);
        let row = registry.rows().remove(0);
        assert!(row.enabled() && !row.lacks_approval());
        registry.fail(&enable, (undo, "no".to_owned()));
        assert_eq!(registry.grants[0].state, GrantState::NeedsApproval);
        assert!(!registry.rows()[0].enabled());
    }

    fn a_failed_command_puts_back_what_it_flipped_and_a_command_on_nothing_flips_nothing() {
        let commands = [
            Command::Enable {
                extension: "dw".to_owned(),
                reviewed: String::new(),
            },
            Command::Restart("dw".to_owned()),
            put(),
        ];
        let mut registry = loaded();
        let before = registry.rows();
        for command in commands {
            let undo = registry.flip(&command);
            assert!(undo.is_some(), "{command:?}");
            registry.fail(&command, (undo, "no".to_owned()));
        }
        let after = registry.rows();
        let reasons: Vec<_> = after.iter().map(|row| row.last_error.clone()).collect();
        assert_eq!(
            after.first().map(|row| (row.desired, row.state)),
            before.first().map(|row| (row.desired, row.state))
        );
        assert_eq!(reasons, [Some("no".to_owned())]);
        assert_eq!(registry.setting("dw.k", None), None);
        assert_eq!(
            registry.flip(&Command::Enable {
                extension: "none".to_owned(),
                reviewed: String::new()
            }),
            None
        );
    }

    const CASES: [fn(); 5] = [
        turning_on_shows_every_permission_approved_and_a_refusal_takes_them_back,
        a_refusal_keeps_its_reason_when_the_same_update_was_read_meanwhile,
        accepting_drops_the_waiting_line_at_once_and_a_refusal_returns_it_with_the_reason,
        a_refusal_never_puts_an_older_update_over_one_read_meanwhile,
        a_failed_command_puts_back_what_it_flipped_and_a_command_on_nothing_flips_nothing,
    ];

    #[test]
    fn a_command_shows_at_once_and_a_refusal_takes_it_back() {
        for case in CASES {
            case();
        }
    }
}
