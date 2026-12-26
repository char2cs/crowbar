use panehost::BrowseAction;
use protocol::PaneId;

use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(crate) fn browse(
        &mut self,
        pane: &PaneId,
        action: &BrowseAction,
    ) -> panehost::Result<()> {
        if let BrowseAction::Go(url) = action {
            self.save_address(pane.clone(), url.as_str());
        }
        let opens_with_its_view =
            matches!(action, BrowseAction::Go(_)) && !self.host.has_view(pane);
        if opens_with_its_view {
            return Ok(());
        }
        self.host.browse(pane, action)
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use browser::PageUrl;
    use protocol::{PaneTypeId, Params};
    use webview::{Call, MockPlatform, PageEvent};

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::BROWSER;
    use crate::system::test_support::{FakeSpace, ShellRig, mock_host, shell_rig};

    const FIRST: &str = "https://first.test/";
    const SECOND: &str = "https://second.test/";

    fn rig_with_browser() -> (ShellRig, PaneId) {
        let mut rig = shell_rig();
        let browser = protocol::PaneOpen {
            type_id: PaneTypeId::new(BROWSER).unwrap(),
            params: Params::default(),
            file: None,
            url: None,
            mode: protocol::OpenMode::Kept,
        };
        crate::system::test_support::open_chat(&mut rig.shell, "c1");
        let chat = rig.shell.layout().tabs()[0].pane_ids()[0].clone();
        let opened = rig.shell.requested_open(&chat, browser);
        rig.shell.apply(opened);
        let pane = rig.shell.layout().tabs()[0].pane_ids()[1].clone();
        (rig, pane)
    }

    fn go(
        shell: &mut ShellState,
        pane: &PaneId,
        url: &str,
    ) {
        let page = PageUrl::parse(url).unwrap();
        shell.browse(pane, &BrowseAction::Go(page)).unwrap();
    }

    fn show(
        shell: &mut ShellState,
        pane: &PaneId,
    ) {
        let bounds = webview::Bounds {
            x: 0.0,
            y: 0.0,
            width: 400.0,
            height: 300.0,
        };
        let shown = panehost::VisiblePane::whole(pane.clone(), bounds, webview::Corners::default());
        let main = panehost::PaneWindow::new(webview::ParentWindow::X11(9), vec![shown]);
        shell.sync((main, Vec::new()), &());
    }

    fn report(
        rig: &mut ShellRig,
        event: PageEvent,
    ) {
        let views = rig.mock.calls().into_iter();
        let mut browsers = views.filter_map(|call| match call {
            Call::Create {
                id,
                kind: webview::Kind::Browser,
                ..
            } => Some(id),
            _ => None,
        });
        let view = browsers.next().expect("a browser view");
        rig.mock.simulate_page(view, event).unwrap();
        let inbox = rig.shell.host().inbox();
        while let Ok(inbound) = inbox.try_recv() {
            let heard = rig.shell.handle_ipc(inbound);
            rig.shell.apply(heard.opens);
        }
    }

    fn opened_after_restart(
        rig: ShellRig,
        pane: &PaneId,
    ) -> Vec<String> {
        let ShellRig { shell, files, .. } = rig;
        drop(shell);
        let mock = Rc::new(MockPlatform::default());
        let space = Rc::new(FakeSpace::default());
        let mut again = ShellState::new(mock_host(&mock), files.store(), space).unwrap();
        show(&mut again, pane);
        let calls = mock.calls().into_iter();
        let navigated = calls.filter_map(|call| match call {
            Call::Navigate { url, .. } => Some(url),
            _ => None,
        });
        navigated.collect()
    }

    #[test]
    fn going_somewhere_from_a_browser_with_no_page_saves_the_address_its_view_opens_at() {
        let (mut rig, pane) = rig_with_browser();
        go(&mut rig.shell, &pane, FIRST);
        assert_eq!(rig.shell.page_address(&pane), FIRST);
        assert_eq!(opened_after_restart(rig, &pane), [FIRST]);
    }

    type Then = fn(&mut ShellRig, &PaneId);

    const LAST_SENT_CASES: &[(&str, Then)] = &[
        ("an address that never loaded", |rig, pane| {
            go(&mut rig.shell, pane, SECOND);
        }),
        ("an address the page changed itself", |rig, _| {
            report(rig, PageEvent::Moved(SECOND.into()));
        }),
        ("a followed link that has only committed", |rig, _| {
            report(rig, PageEvent::Loading(SECOND.into()));
        }),
        ("a new view reporting its blank page late", |rig, pane| {
            go(&mut rig.shell, pane, SECOND);
            report(rig, PageEvent::Loading("about:blank".into()));
            report(rig, PageEvent::Loaded("about:blank".into()));
        }),
    ];

    #[test]
    fn after_a_restart_a_browser_loads_the_address_it_was_last_sent_to() {
        for (name, then) in LAST_SENT_CASES {
            let (mut rig, pane) = rig_with_browser();
            go(&mut rig.shell, &pane, FIRST);
            show(&mut rig.shell, &pane);
            report(&mut rig, PageEvent::Loading(FIRST.into()));
            report(&mut rig, PageEvent::Loaded(FIRST.into()));
            then(&mut rig, &pane);
            assert_eq!(opened_after_restart(rig, &pane), [SECOND], "{name}");
        }
    }

    fn loaded_browser() -> (ShellRig, PaneId) {
        let (mut rig, pane) = rig_with_browser();
        go(&mut rig.shell, &pane, FIRST);
        show(&mut rig.shell, &pane);
        report(&mut rig, PageEvent::Loaded(FIRST.into()));
        (rig, pane)
    }

    #[test]
    fn a_link_that_wants_a_new_window_opens_a_browser_tab_beside_its_page() {
        let (mut rig, pane) = loaded_browser();
        report(&mut rig, PageEvent::Pressed);
        report(&mut rig, PageEvent::NewWindow(SECOND.into()));
        let layout = rig.shell.layout();
        let tab = layout.tab_of(&pane).expect("the tab");
        let strip = tab.group_of(&pane).expect("the strip").tabs().to_vec();
        assert_eq!(strip.len(), 2, "{strip:?}");
        assert_eq!(strip[0], pane, "beside the page that asked");
        let opened = layout.pane(&strip[1]).expect("the new pane");
        assert_eq!(opened.type_id.as_str(), BROWSER);
        let state = opened.state.as_value();
        assert_eq!(state["url"], SECOND);
    }
}
