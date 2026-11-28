use std::sync::atomic::Ordering;

use crate::store::system_check::{SystemCheck, Tool, ToolReport};

impl SystemCheck {
    /// Answers every tool as installed and signed in, dropping the probes still out.
    pub fn answer_installed(&self) {
        let installed = ToolReport {
            installed: true,
            authed: true,
            ..ToolReport::default()
        };
        if let Ok(mut reports) = self.reports.lock() {
            self.round.fetch_add(1, Ordering::SeqCst);
            reports.extend(Tool::ALL.map(|tool| (tool, installed.clone())));
        }
        (self.signal)();
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use tokio::runtime::Handle;

    use super::*;
    use crate::live::ChangeSignal;
    use crate::test_support::state;

    fn quiet() -> ChangeSignal {
        Arc::new(|| {})
    }

    fn installed(check: &SystemCheck) -> [bool; 3] {
        Tool::ALL.map(|tool| check.report(tool).is_some_and(|report| report.installed))
    }

    #[tokio::test]
    async fn a_seeded_check_has_every_tool_installed_at_once() {
        let (state, _daemon) = state();
        let client = state.hosts[0].client.clone();
        let check = SystemCheck::start(client, Handle::current(), quiet());
        check.answer_installed();
        assert_eq!(installed(&check), [true; 3]);
    }
}
