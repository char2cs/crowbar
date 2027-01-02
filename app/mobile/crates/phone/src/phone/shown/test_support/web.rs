use std::cell::{Cell, RefCell};
use std::rc::Rc;
use std::sync::Arc;

use daemonapi::FakeDaemon;
use panehost::{
    Config, ExtensionView, IdeTab, Offer, PaneHost, PaneTables, ViewScope, register_core_panes,
};
use protocol::{ExtensionId, ExtensionStatus, HostId, PairedHost, ShellFrame};
use serde_json::Value;
use store::extensions::{PageCall, SlotAction, ThreadSlots, ViewTarget};
use store::{DraftThread, Outcome};
use webview::{Call, Id, MockPlatform, PageEvent, Visibility};

use crate::phone::shown::ports::composing::Composing;
use crate::phone::shown::ports::pages::Pages;
use crate::phone::shown::test_support::desk::BOARD;

const READY: &str = r#"{"sdk":1,"kind":"pane.register","typeId":"core.chat","sdkVersion":"1.0"}"#;

#[derive(Default)]
pub(crate) struct Web {
    mock: Rc<MockPlatform>,
    tables: PaneTables,
    pub(crate) slots: RefCell<Option<ThreadSlots>>,
    pub(crate) agents: Cell<u64>,
    pub(crate) gone: RefCell<Vec<String>>,
    pub(crate) acted: RefCell<Vec<(String, String)>>,
    pub(crate) asked_for: RefCell<Option<(String, DraftThread)>>,
    pub(crate) asked_again: Cell<u32>,
    pub(crate) gone_folders: RefCell<Vec<String>>,
    pub(crate) view: RefCell<Option<(String, ViewTarget)>>,
    pub(crate) called: RefCell<Vec<(String, String)>>,
    screen: Cell<f64>,
}

impl Web {
    pub(crate) fn host(&self) -> PaneHost {
        let local = HostId::new("local").unwrap();
        let tables = self.tables.clone();
        tables.ide_tabs.declare(&local, [review()]);
        tables.views.declare(&local, [board()]);
        let config = Config {
            scheme: "crowbar".into(),
            host: local,
            page_handler: None,
        };
        let webviews = webview::Host::with_platform(Rc::<MockPlatform>::clone(&self.mock));
        let daemon: Arc<FakeDaemon> = FakeDaemon::shared();
        let mut host = PaneHost::new(config, webviews, tables, daemon);
        register_core_panes(host.registry_mut(), "chat/index.html").unwrap();
        host
    }

    pub(crate) fn declare_no_tabs_on(
        &self,
        host: &HostId,
    ) {
        self.tables.ide_tabs.declare(host, []);
    }

    pub(crate) fn live(&self) -> usize {
        self.mock.live_views().len()
    }

    pub(crate) fn shown(&self) -> Option<Id> {
        let live = self.mock.live_views();
        live.into_iter().find(|view| self.is_seen(*view))
    }

    fn is_seen(
        &self,
        view: Id,
    ) -> bool {
        let calls = self.mock.calls();
        let last = calls.iter().rev().find_map(|call| match call {
            Call::SetVisibility { id, visibility } if *id == view => Some(*visibility),
            Call::Create { id, visibility, .. } if *id == view => Some(*visibility),
            _ => None,
        });
        last == Some(Visibility::Shown) && self.has_room(view)
    }

    fn has_room(
        &self,
        view: Id,
    ) -> bool {
        let on_screen = |place: webview::Bounds| place.width > 0.0 && place.x < self.screen.get();
        self.place_of(view).is_some_and(on_screen)
    }

    pub(crate) fn on_a_screen(width: f32) -> Rc<Self> {
        let web = Self::default();
        web.screen.set(width.into());
        Rc::new(web)
    }

    pub(crate) fn waiting(&self) -> Option<webview::Bounds> {
        let mut live = self.mock.live_views().into_iter();
        let aside = live.find(|view| !self.is_seen(*view))?;
        self.place_of(aside)
    }

    pub(crate) fn place(&self) -> webview::Bounds {
        let shown = self.shown().and_then(|view| self.place_of(view));
        shown.expect("a page is shown")
    }

    fn place_of(
        &self,
        view: Id,
    ) -> Option<webview::Bounds> {
        let calls = self.mock.calls();
        calls.iter().rev().find_map(|call| match call {
            Call::Place { id, placement } | Call::PlaceWithKeyboard { id, placement, .. }
                if *id == view =>
            {
                Some(placement.clip)
            },
            Call::Create { id, bounds, .. } if *id == view => Some(*bounds),
            _ => None,
        })
    }

    pub(crate) fn post(
        &self,
        view: Id,
        frame: &str,
    ) {
        let script = self.mock.script_of(view).expect("the page's first script");
        let (_, token) = script.split_once(r#""token":""#).expect("a token");
        let (token, _) = token.split_once('"').expect("a token");
        let calls = self.mock.calls().into_iter().rev();
        let mut loads = calls.filter_map(|call| load_of(&call, view));
        let load = loads.next().expect("the page was loaded");
        let said = format!("{token}.{load}:{frame}");
        self.mock.simulate_ipc(view, &said).expect("the page");
    }

    pub(crate) fn ready(&self) {
        for view in self.mock.live_views() {
            self.post(view, READY);
        }
    }

    pub(crate) fn end_the_spare(&self) {
        self.end_of(self.mock.live_views()[0]);
    }

    pub(crate) fn end(&self) {
        self.end_of(self.shown().expect("a page is shown"));
    }

    fn end_of(
        &self,
        view: Id,
    ) {
        self.mock.simulate_page(view, PageEvent::Ended).unwrap();
    }

    pub(crate) fn say(
        &self,
        frame: &str,
    ) {
        let view = self.shown().expect("a page is shown");
        self.post(view, frame);
    }

    pub(crate) fn address(&self) -> String {
        let view = self.shown().expect("a page is shown");
        let calls = self.mock.calls().into_iter().rev();
        let mut addresses = calls.filter_map(|call| match call {
            Call::Navigate { id, url } if id == view => Some(url),
            _ => None,
        });
        addresses.next().expect("the page was loaded")
    }

    pub(crate) fn keys(&self) -> Vec<&'static str> {
        let calls = self.mock.calls().into_iter();
        let keys = calls.filter_map(|call| match call {
            Call::Focus { .. } => Some("focus"),
            Call::FocusParent { .. } => Some("focus_parent"),
            _ => None,
        });
        keys.collect()
    }

    pub(crate) fn told(
        &self,
        view: Id,
    ) -> Vec<String> {
        let calls = self.mock.calls().into_iter();
        let told = calls.filter_map(|call| match call {
            Call::Eval { id, script } if id == view => Some(script.replace('\\', "")),
            _ => None,
        });
        told.collect()
    }

    pub(crate) fn heard(
        &self,
        words: &str,
    ) -> bool {
        let view = self.shown().expect("a page is shown");
        self.told(view).iter().any(|script| script.contains(words))
    }

    pub(crate) fn give(
        &self,
        chips: &str,
    ) {
        let read = |items: &str| serde_json::from_str(items).expect("slots");
        let ShellFrame::ThreadHeaderChips { items } = read(chips) else {
            panic!("{chips}");
        };
        self.slots.replace(Some(ThreadSlots {
            chips: items,
            notices: serde_json::from_str("[]").unwrap(),
            composer_actions: serde_json::from_str("[]").unwrap(),
            attachment_types: serde_json::from_str("[]").unwrap(),
            block_renderers: serde_json::from_str("[]").unwrap(),
        }));
    }
}

fn load_of(
    call: &Call,
    view: Id,
) -> Option<String> {
    let (id, said) = match call {
        Call::Eval { id, script } => (id, script.split_once("__crowbarReaddress(")?.1),
        Call::Navigate { id, url } | Call::Readdress { id, url } => (id, url.split_once("g=")?.1),
        _ => return None,
    };
    (*id == view).then(|| said.trim_end_matches(')').to_owned())
}

fn board() -> ExtensionView {
    ExtensionView {
        extension: ExtensionId::new("flows").unwrap(),
        id: BOARD.to_owned(),
        entry: "ui/index.html#board".to_owned(),
        scope: ViewScope::Folder,
    }
}

fn review() -> IdeTab {
    IdeTab {
        extension: ExtensionId::new("git").unwrap(),
        id: "review".to_owned(),
        title: "Review".to_owned(),
        entry: "ui/index.html#review".to_owned(),
        offer: Offer::Thread,
        opened_by: vec!["git.openReview".to_owned()],
    }
}

impl Pages for Web {
    fn hosts(&self) -> Vec<PairedHost> {
        Vec::new()
    }

    fn agents(&self) -> u64 {
        self.agents.get()
    }

    fn slots(
        &self,
        _: &str,
    ) -> Option<ThreadSlots> {
        self.slots.borrow().clone()
    }

    fn thread_view(
        &self,
        thread: &str,
    ) -> Option<ViewTarget> {
        self.folder_view(thread)
    }

    fn folder_view(
        &self,
        folder: &str,
    ) -> Option<ViewTarget> {
        let (owned, view) = self.view.borrow().clone()?;
        (owned == folder).then_some(view)
    }

    fn departed(&self) -> Vec<String> {
        self.gone.take()
    }

    fn statuses(
        &self,
        _: &HostId,
    ) -> Vec<ExtensionStatus> {
        Vec::new()
    }

    fn call(
        &self,
        space: &str,
        asked: PageCall,
    ) {
        let called = (space.to_owned(), asked.action);
        self.called.borrow_mut().push(called);
    }

    fn follow_dialog(
        &self,
        _: (&str, Option<&str>),
        _: Option<&str>,
        then: &Value,
    ) -> Option<Outcome> {
        let chat = then.get("thread")?.as_str()?.to_owned();
        Some(Outcome::OpenChat {
            chat,
            project: "inv".to_owned(),
        })
    }

    fn act(
        &self,
        (_, thread): (&str, &str),
        action: &SlotAction,
    ) -> bool {
        let acted = (thread.to_owned(), action.action.clone());
        self.acted.borrow_mut().push(acted);
        true
    }
}

impl Composing for Web {
    fn settled(
        &self,
        draft: DraftThread,
    ) -> DraftThread {
        draft
    }

    fn outside_a_gone_folder(
        &self,
        draft: &DraftThread,
    ) -> Option<DraftThread> {
        let is_gone = self.gone_folders.borrow().contains(&draft.folder);
        is_gone.then(|| DraftThread {
            folder: String::new(),
            ..draft.clone()
        })
    }

    fn follow_places(
        &self,
        wanted: Option<(&str, &DraftThread)>,
    ) {
        let wanted = wanted.map(|(pane, draft)| (pane.to_owned(), draft.clone()));
        self.asked_for.replace(wanted);
    }

    fn send_places_again(
        &self,
        _: &str,
    ) {
    }

    fn ask_places_again(
        &self,
        _: &str,
    ) {
        self.asked_again.update(|times| times + 1);
    }

    fn extension_name(
        &self,
        _: &str,
        extension: &str,
    ) -> Option<String> {
        Some(extension.to_owned())
    }
}
