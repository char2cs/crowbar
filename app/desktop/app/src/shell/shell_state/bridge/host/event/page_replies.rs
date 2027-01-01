use panehost::ExtensionEvent;
use protocol::{ExtensionStatus, HostId, PaneId, RequestId, RpcError};
use serde_json::Value;

use crate::shell::shell_state::ShellState;
use crate::shell::shell_state::bridge::host::event::outcome::Outcome;

type Reaches<'a> = dyn Fn(&PaneId, &str) -> bool + 'a;

impl ShellState {
    pub(crate) fn answer_page(
        &mut self,
        pane: &str,
        request: RequestId,
        result: Result<Value, RpcError>,
    ) -> Outcome {
        let Ok(pane) = PaneId::new(pane) else {
            return Outcome::default();
        };
        match self.host.answer(&pane, request, result) {
            Ok(events) => self.react(events),
            Err(error) => {
                tracing::warn!(%error, "a page was not answered");
                Outcome::default()
            },
        }
    }

    pub(crate) fn deliver_extension_event(
        &self,
        event: ExtensionEvent,
    ) {
        if let Err(error) = self.host.deliver_event(event) {
            tracing::warn!(%error, "an extension event did not reach its pages");
        }
    }

    pub(crate) fn computer_back(
        &mut self,
        host: &str,
    ) {
        let host = HostId::new(host).map_err(panehost::Error::from);
        let told = host.and_then(|host| self.host.computer_back(&host));
        if let Err(error) = told {
            tracing::warn!(%error, "the pages of a computer that is back were not loaded");
        }
    }

    pub(crate) fn show_extension_status(
        &mut self,
        status: &ExtensionStatus,
        reaches: &Reaches<'_>,
    ) {
        let layout = self.history.layout();
        let in_space = |pane: &PaneId| reaches(pane, space_in(layout, pane));
        if let Err(error) = self.host.extension_status(status, &in_space, layout) {
            tracing::warn!(%error, "an extension status did not reach its pages");
        }
    }

    pub(crate) fn tab_space_of(
        &self,
        pane: &PaneId,
    ) -> &str {
        space_in(self.history.layout(), pane)
    }
}

fn space_in<'a>(
    layout: &'a layout::Layout,
    pane: &PaneId,
) -> &'a str {
    let tab = layout.tabs().iter().find(|tab| tab.pane(pane).is_some());
    tab.map_or("", layout::Tab::space)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::system::test_support::{open_chat, shell_rig};

    #[test]
    fn a_pane_stands_in_the_space_of_its_tab_and_one_outside_the_layout_in_none() {
        let mut rig = shell_rig();
        rig.space.select("p1");
        open_chat(&mut rig.shell, "t1");
        let pane = rig.shell.showing().unwrap().pane_ids()[0].clone();
        assert_eq!(rig.shell.tab_space_of(&pane), "p1");
        let loose = PaneId::new("gone").unwrap();
        assert_eq!(rig.shell.tab_space_of(&loose), "");
    }
}
