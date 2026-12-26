use layout::Layout;
use protocol::{ExtensionStatus, Lifecycle, PaneId, ShellFrame, StatusKind};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::lifecycle::phase::pane_phase::PanePhase;
use crate::pane_host::lifecycle::phase::stage::Stage;

impl PaneHost {
    pub(crate) fn fail(
        &mut self,
        pane: &PaneId,
        message: String,
    ) -> Result<()> {
        self.halt(pane, PanePhase::Failed(message))
    }

    fn halt(
        &mut self,
        pane: &PaneId,
        phase: PanePhase,
    ) -> Result<()> {
        let Some(runtime) = self.panes.get_mut(pane) else {
            return Ok(());
        };
        runtime.phase = phase;
        runtime.stage = Stage::Shown;
        self.refresh_native_visibility(pane)
    }

    pub(crate) fn apply_status(
        &mut self,
        pane: &PaneId,
        status: &ExtensionStatus,
        layout: &Layout,
    ) -> Result<()> {
        if self.panes.get(pane).is_some_and(PaneRuntime::is_mounted) {
            self.send(pane, &ShellFrame::ExtensionStatus(status.clone()))?;
        }
        if self.has_failed(pane) {
            return Ok(());
        }
        match status.status() {
            StatusKind::Unavailable | StatusKind::Disabled => {
                let reason = status.reason().map_or_else(
                    || format!("extension {:?}", status.status()),
                    ToString::to_string,
                );
                self.halt(pane, PanePhase::Withheld(reason))
            },
            StatusKind::NeedsApproval => {
                let reason = status.reason().map_or_else(
                    || "this extension needs approval in Settings".to_owned(),
                    ToString::to_string,
                );
                self.halt(pane, PanePhase::NeedsApproval(reason))
            },
            StatusKind::Running | StatusKind::Back => self.recover(pane, layout),
        }
    }

    fn has_failed(
        &self,
        pane: &PaneId,
    ) -> bool {
        let runtime = self.panes.get(pane);
        runtime.is_some_and(|runtime| matches!(runtime.phase, PanePhase::Failed(_)))
    }

    fn recover(
        &mut self,
        pane: &PaneId,
        layout: &Layout,
    ) -> Result<()> {
        let Some(runtime) = self.panes.get_mut(pane) else {
            return Ok(());
        };
        if !matches!(
            runtime.phase,
            PanePhase::Withheld(_) | PanePhase::NeedsApproval(_)
        ) || runtime.slot.is_none()
        {
            return Ok(());
        }
        runtime.phase = PanePhase::Mounted;
        let mount = runtime.lifecycle_frame(pane, Lifecycle::Mount, layout.pane(pane));
        self.send(pane, &mount)?;
        self.refresh_native_visibility(pane)
    }
}

#[cfg(test)]
mod tests {
    use protocol::{DisplayText, ExtensionId, HostId};
    use webview::Call;

    use super::*;
    use crate::pane_host::reconcile::PaneDisplay;
    use crate::test_support::{Fixture, fixture, instance, lifecycle_events, register};

    fn a_pages_own_failure_outlives_a_status(
        f: &mut Fixture,
        git: ExtensionId,
    ) {
        let pane = PaneId::new("r").unwrap();
        let running = ExtensionStatus::new(git, StatusKind::Running, None);
        register(f, "r", "ext.git.other");
        let failed = f.host.display(&pane);
        f.host
            .extension_status(&running, &|_| true, &f.layout)
            .unwrap();
        assert_eq!(f.host.display(&pane), failed, "it stays failed");
        let git = ExtensionId::new("git").unwrap();
        for kind in [
            StatusKind::Disabled,
            StatusKind::NeedsApproval,
            StatusKind::Back,
        ] {
            let status = ExtensionStatus::new(git.clone(), kind, None);
            f.host
                .extension_status(&status, &|_| true, &f.layout)
                .unwrap();
            assert_eq!(f.host.display(&pane), failed, "{kind:?}");
        }
        register(f, "r", "ext.git.review");
    }

    #[test]
    fn extension_panes_get_their_own_web_view_kind_and_react_to_status() {
        let mut f = fixture();
        let review = instance("r", "ext.git.review");
        f.sync(&[review], &["r"], Some("r"));
        let git = ExtensionId::new("git").unwrap();
        register(&mut f, "r", "ext.git.review");
        a_pages_own_failure_outlives_a_status(&mut f, git.clone());
        let down = ExtensionStatus::new(
            git.clone(),
            StatusKind::Unavailable,
            Some(DisplayText::new("crashed").unwrap()),
        );
        f.host
            .extension_status(&down, &|_| true, &f.layout)
            .unwrap();
        assert_eq!(
            f.host.display(&PaneId::new("r").unwrap()),
            PaneDisplay::Error {
                message: "crashed".into()
            },
            "error in frame"
        );
        let back = ExtensionStatus::new(git, StatusKind::Back, None);
        f.host
            .extension_status(&back, &|_| true, &f.layout)
            .unwrap();
        assert_eq!(
            f.host.display(&PaneId::new("r").unwrap()),
            PaneDisplay::Web,
            "recovered"
        );
        let mounts = lifecycle_events(&f.mock)
            .iter()
            .filter(|e| **e == Lifecycle::Mount)
            .count();
        assert_eq!(mounts, 3, "mount re-sent with the saved state");
    }

    fn created_kinds(f: &Fixture) -> Vec<webview::Kind> {
        let calls = f.mock.calls().into_iter();
        calls
            .filter_map(|call| match call {
                Call::Create { kind, .. } => Some(kind),
                _ => None,
            })
            .collect()
    }

    #[test]
    fn an_extension_view_is_partitioned_by_its_host_extension_and_install() {
        let mut f = fixture();
        let git = ExtensionId::new("git").unwrap();
        let local = HostId::new("local").unwrap();
        f.host
            .installs
            .declare(&local, [(git.clone(), "i1".to_owned())]);
        f.sync(&[instance("r", "ext.git.review")], &["r"], Some("r"));
        let want = webview::Kind::Extension {
            scheme: "crowbar".into(),
            host: local,
            extension: git,
            install: "i1".into(),
        };
        assert_eq!(created_kinds(&f), [want]);
    }
}
