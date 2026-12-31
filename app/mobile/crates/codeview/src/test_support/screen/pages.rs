use browser::PageUpdate;
use panehost::{HostEvent, IpcMessage, MenuAsk, PaneKind};
use protocol::PaneId;
use serde_json::Value;
use sheet::Frame;
use stage::Page;
use webview::{Call, Id, MenuEntry, Visibility};

use crate::test_support::screen::Screen;
use crate::workspace::pane::page::pages::Place;
use crate::workspace::part::event::Event;
use crate::workspace::part::section::Section;

const KEPT: &str = "ready:";
const STAMPS: u64 = 100;

const UNLISTED: [(&str, &str); 3] = [
    (KEPT, "core.chat"),
    ("modal:", "ext.git.discard"),
    ("", "ext.git.changes"),
];

fn unlisted_kind(page: &PaneId) -> &'static str {
    let mut kinds = UNLISTED.into_iter();
    let kind = kinds.find(|(start, _)| page.as_str().starts_with(start));
    kind.map_or_default(|(_, kind)| kind)
}

impl Screen<'_> {
    pub(super) fn names(&mut self) -> Vec<String> {
        self.workspace.update(self.cx, |workspace, cx| {
            let tabs = workspace.tabs(cx).into_iter();
            tabs.map(|tab| tab.look.label.to_string()).collect()
        })
    }

    pub(crate) fn shown_pane(&mut self) -> PaneId {
        let shown = self
            .workspace
            .read_with(self.cx, |workspace, _| workspace.shown_pane());
        shown.expect("a tab is shown")
    }

    pub(crate) fn shown_page(&mut self) -> PaneId {
        let pane = self.shown_pane();
        assert!(self.view_of(&pane).is_some(), "{pane} has a page");
        pane
    }

    pub(crate) fn show_panel(&mut self) -> PaneId {
        self.turn_to_files();
        let panel = sidebar::ExtensionPanel {
            extension: "git".to_owned(),
            panel: "changes".to_owned(),
        };
        self.workspace.update(self.cx, |workspace, cx| {
            workspace.show_section(Section::Panel(panel), cx);
        });
        self.settle();
        let shown = self.workspace.read_with(self.cx, |workspace, _| {
            workspace.pages.host.panel_ids().next().cloned()
        });
        shown.expect("the panel has a page")
    }

    pub(crate) fn seen_pages(&mut self) -> Vec<PaneId> {
        let calls = self.doubles.mock.calls();
        let is_shown = |view: Id| {
            let told = calls.iter().rev().find_map(|call| match call {
                Call::SetVisibility { id, visibility } if *id == view => Some(*visibility),
                Call::Create { id, visibility, .. } if *id == view => Some(*visibility),
                _ => None,
            });
            told == Some(Visibility::Shown)
        };
        let panes = self.workspace.read_with(self.cx, |workspace, _| {
            let chat = workspace.chat();
            let panels = workspace.pages.host.panel_ids().cloned();
            let tabs = workspace.layout().pane_ids().chain(panels);
            tabs.filter(|pane| Some(pane) != chat.as_ref())
                .collect::<Vec<_>>()
        });
        let seen = |pane: &PaneId| self.view_of(pane).is_some_and(is_shown);
        panes.into_iter().filter(seen).collect()
    }

    pub(crate) fn chat(&mut self) -> PaneId {
        let chat = self
            .workspace
            .read_with(self.cx, |workspace, _| workspace.chat());
        chat.expect("a thread is shown")
    }

    pub(crate) fn passed_on(&self) -> Vec<HostEvent> {
        let told = self.told.borrow();
        let pages = told.iter().filter_map(|event| match event {
            Event::Page(told) => Some(told.as_ref().clone()),
            _ => None,
        });
        pages.collect()
    }

    pub(crate) fn kept_page(&self) -> PaneId {
        let names = (0..STAMPS).map(|stamp| format!("{KEPT}{stamp}"));
        let mut pages = names.filter_map(|name| PaneId::new(name).ok());
        let kept = pages.find(|page| self.view_of(page).is_some());
        kept.expect("a page is kept ready")
    }

    pub(crate) fn live_pages(&self) -> usize {
        self.doubles.mock.live_views().len()
    }

    pub(crate) fn say_ready(
        &mut self,
        page: &PaneId,
    ) {
        let kind = self.workspace.read_with(self.cx, |workspace, _| {
            let held = workspace.layout().pane(page);
            held.map(|held| held.type_id.to_string())
        });
        let kind = kind.unwrap_or_else(|| unlisted_kind(page).to_owned());
        let ready =
            format!(r#"{{"sdk":1,"kind":"pane.register","typeId":"{kind}","sdkVersion":"1.0"}}"#);
        self.page_says(page, &ready);
    }

    pub(crate) fn page_says(
        &mut self,
        page: &PaneId,
        frame: &str,
    ) {
        let said = IpcMessage {
            pane: page.clone(),
            text: frame.to_owned(),
        };
        self.workspace.update_in(self.cx, |workspace, window, cx| {
            workspace.page_said(said.into(), window, cx);
        });
        self.settle();
    }

    pub(crate) fn told(
        &self,
        page: &PaneId,
    ) -> String {
        let view = self.view_of(page).expect("the page is there");
        let scripts = self
            .doubles
            .mock
            .calls()
            .into_iter()
            .filter_map(|call| match call {
                Call::Eval { id, script } if id == view => Some(script),
                _ => None,
            });
        scripts.collect()
    }

    pub(crate) fn browsed_to(
        &mut self,
        pane: &PaneId,
        url: &str,
    ) {
        let update = PageUpdate::Loaded {
            url: url.to_owned(),
        };
        let event = HostEvent::BrowserPage {
            pane: pane.clone(),
            update,
        };
        self.workspace.update(self.cx, |workspace, cx| {
            workspace.pages_did(vec![event], cx);
        });
        self.settle();
    }

    pub(crate) fn page_menu(
        &mut self,
        page: &PaneId,
        at: (f64, f64),
    ) {
        let entry = MenuEntry::Item {
            label: "Open".to_owned(),
            enabled: true,
            checked: false,
            tooltip: None,
        };
        let ask = MenuAsk::new(page.clone(), (vec![entry], at), Box::new(|_| {}));
        self.workspace.update_in(self.cx, |workspace, window, cx| {
            workspace.page_menu_asked(ask, window, cx);
        });
        self.settle();
    }

    pub(crate) fn state_of(
        &mut self,
        pane: &PaneId,
    ) -> Value {
        let state = self.workspace.read_with(self.cx, |workspace, _| {
            let held = workspace.layout().pane(pane);
            held.map(|held| held.state.as_value().clone())
        });
        state.expect("the tab is there")
    }

    pub(crate) fn param_of(
        &mut self,
        pane: &PaneId,
        name: &str,
    ) -> Option<String> {
        self.workspace.read_with(self.cx, |workspace, _| {
            let held = workspace.layout().pane(pane)?;
            held.params.get(name).map(str::to_owned)
        })
    }

    pub(crate) fn kind_of(
        &mut self,
        pane: &PaneId,
    ) -> Option<PaneKind> {
        self.workspace
            .read_with(self.cx, |workspace, _| workspace.editors.kind_of(pane))
    }

    pub(crate) fn place_of_code(&mut self) -> Frame {
        self.place_of(Page::Code)
    }

    pub(crate) fn place_of_panel(&mut self) -> Frame {
        self.place_of(Page::Files)
    }

    fn place_of(
        &mut self,
        page: Page,
    ) -> Frame {
        self.settle();
        let place: Option<Place> = self
            .workspace
            .read_with(self.cx, |workspace, _| match page {
                Page::Code => workspace.pages.code,
                _ => workspace.pages.panel,
            });
        let (bounds, _) = place.expect("the page is shown");
        Frame {
            x: bounds.origin.x.into(),
            y: bounds.origin.y.into(),
            width: bounds.size.width.into(),
            height: bounds.size.height.into(),
        }
    }

    pub(super) fn view_of(
        &self,
        pane: &PaneId,
    ) -> Option<Id> {
        let workspace = self.workspace.clone();
        self.cx.read(|cx| {
            let host = &workspace.read(cx).pages.host;
            host.handle(pane).ok().map(webview::Handle::id)
        })
    }
}
