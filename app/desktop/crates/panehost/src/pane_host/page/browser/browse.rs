use protocol::PaneId;

use crate::error::{Error, Result};
use crate::pane_host::PaneHost;
use crate::pane_host::page::browser::browse_action::BrowseAction;
use crate::pane_host::slot::Slot;
use crate::pane_host::slot::is_browser;

impl PaneHost {
    pub fn browse(
        &self,
        pane: &PaneId,
        action: &BrowseAction,
    ) -> Result<()> {
        let slot = self.browser_slot(pane)?;
        match action {
            BrowseAction::Go(url) => slot.handle.navigate(url.as_str())?,
            BrowseAction::Back => slot.handle.eval("history.back()")?,
            BrowseAction::Forward => slot.handle.eval("history.forward()")?,
            BrowseAction::Reload => slot.handle.eval("location.reload()")?,
            BrowseAction::Pick => slot.handle.eval(&browser::pick_script())?,
            BrowseAction::CancelPick => slot.handle.eval(&browser::cancel_pick_script())?,
            BrowseAction::Script(script) => {
                slot.owner.take_press();
                slot.handle.eval(script)?;
            },
        }
        Ok(())
    }

    pub(crate) fn browser_slot(
        &self,
        pane: &PaneId,
    ) -> Result<&Slot> {
        let browsing = self
            .panes
            .get(pane)
            .is_some_and(|runtime| is_browser(&runtime.type_id));
        if !browsing {
            return Err(Error::NotShown(pane.clone()));
        }
        self.slot_of(pane)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use webview::{Call, PageEvent};

    use crate::catalog::PaneLifecycle;
    use crate::pane_host::slot::HostEvent;
    use crate::test_support::{browser_at, fixture, instance, pane_type};

    fn a_script_runs_in_the_page_of_a_browser_pane_only() {
        let mut f = fixture();
        f.host
            .registry_mut()
            .register(pane_type("core.browser", PaneLifecycle::KeepAlive))
            .unwrap();
        let panes = [
            browser_at("b1", "https://example.com/"),
            instance("p1", "core.chat"),
        ];
        f.sync(&panes, &["b1", "p1"], Some("b1"));
        let script = BrowseAction::Script("return 1".into());
        assert!(f.host.browse(&PaneId::new("b1").unwrap(), &script).is_ok());
        assert!(f.host.browse(&PaneId::new("p1").unwrap(), &script).is_err());
        let ran = f
            .mock
            .calls()
            .into_iter()
            .any(|call| matches!(call, Call::Eval { script, .. } if script == "return 1"));
        assert!(ran, "the script reached the web view");
    }

    fn windows_opened_after(script: Option<&str>) -> usize {
        let mut f = fixture();
        f.host
            .registry_mut()
            .register(pane_type("core.browser", PaneLifecycle::KeepAlive))
            .unwrap();
        let panes = [browser_at("b1", "https://example.com/")];
        f.sync(&panes, &["b1"], Some("b1"));
        let view = f.view_of("b1");
        f.mock.simulate_page(view, PageEvent::Pressed).unwrap();
        if let Some(script) = script {
            let action = BrowseAction::Script(script.into());
            f.host.browse(&PaneId::new("b1").unwrap(), &action).unwrap();
        }
        let asked = PageEvent::NewWindow("https://a.test/".into());
        f.mock.simulate_page(view, asked).unwrap();
        let inbox = f.host.inbox();
        let heard = std::iter::from_fn(|| inbox.try_recv().ok());
        heard
            .flat_map(|inbound| f.host.handle_ipc(inbound, &f.layout).unwrap())
            .filter(|event| matches!(event, HostEvent::OpenRequested { .. }))
            .count()
    }

    fn a_window_a_script_asks_for_is_not_owed_to_a_press_made_before_it() {
        assert_eq!(windows_opened_after(None), 1, "the user's press");
        assert_eq!(windows_opened_after(Some("link.click()")), 0);
    }

    fn a_pane_without_a_browser_view_cannot_be_browsed() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        let result = f
            .host
            .browse(&PaneId::new("p1").unwrap(), &BrowseAction::Reload);
        assert!(matches!(result, Err(Error::NotShown(_))), "{result:?}");
    }

    const CASES: [fn(); 3] = [
        a_script_runs_in_the_page_of_a_browser_pane_only,
        a_window_a_script_asks_for_is_not_owed_to_a_press_made_before_it,
        a_pane_without_a_browser_view_cannot_be_browsed,
    ];

    #[test]
    fn only_a_browser_page_is_driven_and_only_a_press_owes_it_a_window() {
        for case in CASES {
            case();
        }
    }
}
