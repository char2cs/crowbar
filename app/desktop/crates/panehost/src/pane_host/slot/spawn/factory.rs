use std::cell::Cell;
use std::sync::Arc;

use webview::{Bounds, IpcHandler, Visibility};

use crate::catalog::Surface;
use crate::error::Result;
use crate::pane_host::context::chrome::page_grounds::PageGrounds;
use crate::pane_host::slot::Slot;
use crate::pane_host::slot::holder::id::Id;
use crate::pane_host::slot::holder::owner::Owner;
use crate::pane_host::slot::holder::token::Token;
use crate::pane_host::slot::inbox::Gate;
use crate::pane_host::slot::inbox::drop_handler;
use crate::pane_host::slot::inbox::open_envelope;
use crate::pane_host::slot::inbox::press_handler;
use crate::pane_host::slot::inbox::{page_handler, pick_handler};
use crate::pane_host::slot::spawn::bootstrap::bootstrap_script;
use crate::pane_host::slot::spawn::config::Config;
use crate::pane_host::slot::spawn::request::{BLANK_URL, Request};
use crate::scheme::DroppedFiles;

pub(crate) struct Factory {
    webviews: webview::Host,
    config: Config,
    gate: Arc<Gate>,
    dropped: DroppedFiles,
    next: Cell<u64>,
    grounds: Cell<PageGrounds>,
}

impl Factory {
    pub(crate) fn new(
        webviews: webview::Host,
        config: Config,
        gate: Arc<Gate>,
        dropped: DroppedFiles,
    ) -> Self {
        Self {
            webviews,
            config,
            gate,
            dropped,
            next: Cell::new(0),
            grounds: Cell::default(),
        }
    }

    pub(crate) fn grounds(&self) -> PageGrounds {
        self.grounds.get()
    }

    pub(crate) fn set_grounds(
        &self,
        grounds: PageGrounds,
    ) -> PageGrounds {
        self.grounds.replace(grounds)
    }

    pub(crate) fn clear_browsing_data(&self) -> webview::Result<()> {
        self.webviews.clear_browsing_data()
    }

    pub(crate) fn desktop(&self) -> webview::Desktop {
        self.webviews.desktop()
    }

    pub(crate) fn settle(&self) -> webview::Result<()> {
        self.webviews.settle()
    }

    pub(crate) fn create(
        &self,
        request: Request,
    ) -> Result<Slot> {
        let Request {
            parent,
            kind,
            placement,
            surface,
        } = request;
        let id = Id(self.next.get());
        self.next.set(id.0 + 1);
        let owner = Owner::new(Token::random()?);
        let config = self.config_for(&kind, (placement.clip, surface), &owner);
        let handle = self.webviews.create_in(parent, config)?;
        Ok(Slot {
            id,
            kind,
            handle,
            owner,
        })
    }

    fn config_for(
        &self,
        kind: &webview::Kind,
        (bounds, surface): (Bounds, Option<Surface>),
        owner: &Owner,
    ) -> webview::Config {
        if *kind == webview::Kind::Browser {
            return self.browser_config(bounds, owner);
        }
        self.pane_config((kind.clone(), bounds, surface), owner)
    }

    fn browser_config(
        &self,
        bounds: Bounds,
        owner: &Owner,
    ) -> webview::Config {
        webview::Config {
            url: BLANK_URL.into(),
            bounds,
            kind: webview::Kind::Browser,
            visibility: Visibility::Hidden,
            background: None,
            initialization_script: None,
            on_ipc: pick_handler(owner.clone(), self.gate.sink()),
            on_page: Some(press_handler(
                Some(drop_handler(
                    Some(page_handler(owner.clone(), self.gate.sink())),
                    owner.clone(),
                    (self.gate.sink(), None),
                )),
                owner.clone(),
                self.gate.sink(),
            )),
        }
    }

    fn pane_config(
        &self,
        (kind, bounds, surface): (webview::Kind, Bounds, Option<Surface>),
        owner: &Owner,
    ) -> webview::Config {
        webview::Config {
            url: BLANK_URL.into(),
            bounds,
            kind,
            visibility: Visibility::Hidden,
            background: self.grounds.get().behind(surface),
            initialization_script: Some(bootstrap_script(
                &self.config.scheme,
                &self.config.host,
                owner.token(),
            )),
            on_ipc: self.ipc_for(owner),
            on_page: Some(press_handler(
                Some(drop_handler(
                    self.config.page_handler.clone(),
                    owner.clone(),
                    (self.gate.sink(), Some(self.dropped.clone())),
                )),
                owner.clone(),
                self.gate.sink(),
            )),
        }
    }

    fn ipc_for(
        &self,
        owner: &Owner,
    ) -> IpcHandler {
        let owner = owner.clone();
        let gate = Arc::clone(&self.gate);
        Arc::new(move |text| deliver(&owner, &gate, &text))
    }
}

fn deliver(
    owner: &Owner,
    gate: &Gate,
    text: &str,
) {
    let Some((sent, generation, frame)) = open_envelope(text) else {
        return;
    };
    let Some(pane) = owner.resolve((sent, generation)) else {
        return;
    };
    gate.admit(pane, frame);
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use protocol::{HostId, PaneId};
    use webview::{Bounds, Call, Color, MockPlatform, ParentWindow};

    use super::*;
    use crate::pane_host::slot::inbox::{HostReport, Inbound, IpcMessage, Origin};
    use crate::scheme::DroppedFiles;
    use crate::test_support::MemoryDisk;
    use webview::Placement;

    fn factory(mock: &Rc<MockPlatform>) -> (Factory, async_channel::Receiver<Inbound>) {
        factory_on(mock, &Arc::default())
    }

    fn factory_on(
        mock: &Rc<MockPlatform>,
        disk: &Arc<MemoryDisk>,
    ) -> (Factory, async_channel::Receiver<Inbound>) {
        let (sink, inbox) = async_channel::unbounded();
        let config = Config {
            scheme: "crowbar".into(),
            host: HostId::new("local").unwrap(),
            page_handler: None,
        };
        let webviews = webview::Host::with_platform(Rc::<MockPlatform>::clone(mock));
        let dropped = DroppedFiles::new(Arc::<MemoryDisk>::clone(disk));
        (
            Factory::new(webviews, config, Arc::new(Gate::new(sink)), dropped),
            inbox,
        )
    }

    fn square() -> Bounds {
        Bounds {
            x: 0.0,
            y: 0.0,
            width: 10.0,
            height: 10.0,
        }
    }

    fn request() -> Request {
        Request {
            parent: ParentWindow::X11(3),
            kind: webview::Kind::Core,
            placement: Placement::whole(square()),
            surface: None,
        }
    }

    #[test]
    fn slots_are_born_hidden_and_blank_so_nothing_loads_before_the_origin_is_known() {
        let mock = Rc::new(MockPlatform::default());
        let (factory, _inbox) = factory(&mock);
        let slot = factory.create(request()).unwrap();
        assert!(
            matches!(
                mock.calls().first(),
                Some(Call::Create { url, visibility: Visibility::Hidden, parent: ParentWindow::X11(3), .. })
                    if url == BLANK_URL
            ),
            "{:?}",
            mock.calls()
        );
        assert_eq!(slot.id, Id(0), "first slot id");
        assert_eq!(factory.create(request()).unwrap().id, Id(1), "ids advance");
    }

    const SURFACE: Color = Color {
        red: 10,
        green: 20,
        blue: 30,
        alpha: 255,
    };

    fn created_backgrounds(mock: &MockPlatform) -> Vec<Option<Color>> {
        mock.calls()
            .iter()
            .filter_map(|call| match call {
                Call::Create { background, .. } => Some(*background),
                _ => None,
            })
            .collect()
    }

    #[test]
    fn a_pane_view_is_born_in_the_surface_colour_and_a_browser_view_keeps_the_engine_default() {
        let mock = Rc::new(MockPlatform::default());
        let (factory, _inbox) = factory(&mock);
        factory.set_grounds(PageGrounds {
            pane: Some(SURFACE),
            sidebar: None,
        });
        factory.create(request()).unwrap();
        let mut browser = request();
        browser.kind = webview::Kind::Browser;
        factory.create(browser).unwrap();
        assert_eq!(
            created_backgrounds(&mock),
            vec![Some(SURFACE), None],
            "pane, browser"
        );
    }

    #[test]
    fn a_file_dropped_on_a_browser_page_is_taken_from_the_site_and_reported_for_its_pane() {
        let mock = Rc::new(MockPlatform::default());
        let (factory, inbox) = factory(&mock);
        let owner = Owner::default();
        owner.assign(PaneId::new("b1").unwrap());
        let config = factory.browser_config(square(), &owner);
        let dropped = webview::PageEvent::FilesDropped {
            paths: vec!["/tmp/a.rs".into()],
            x: 1.0,
            y: 2.0,
        };
        let taken = config.on_page.is_some_and(|on_page| on_page(dropped));
        let report = HostReport::FilesDropped {
            paths: vec!["/tmp/a.rs".into()],
            x: 1.0,
            y: 2.0,
        };
        let expected = Inbound::host(PaneId::new("b1").unwrap(), report);
        assert_eq!((taken, inbox.try_recv().ok()), (true, Some(expected)));
    }

    #[test]
    fn only_a_native_drop_on_a_pane_page_grants_that_pane_the_file() {
        let mock = Rc::new(MockPlatform::default());
        let disk = Arc::<MemoryDisk>::default();
        let (factory, inbox) = factory_on(&mock, &disk);
        let path = disk.file("/drop/pic.png", b"pixels");
        let slot = factory.create(request()).unwrap();
        let generation = slot.owner.assign(PaneId::new("p1").unwrap());
        let readable = || {
            let pane = PaneId::new("p1").unwrap();
            factory.dropped.read(&pane, &path, 64).is_ok()
        };
        let paths = [path.display().to_string()];
        let forged = serde_json::json!({ "sdk": 1, "kind": "shell.files-dropped", "paths": paths, "x": 1, "y": 2 });
        mock.simulate_ipc(
            slot.handle.id(),
            &format!("{}.{generation}:{forged}", slot.owner.token().as_str()),
        )
        .unwrap();
        let from_host = inbox
            .try_recv()
            .is_ok_and(|inbound| matches!(inbound.0, Origin::Host { .. }));
        let posted = (from_host, readable());
        let dropped = || webview::PageEvent::FilesDropped {
            paths: vec![path.clone()],
            x: 1.0,
            y: 2.0,
        };
        let on_browser = factory.browser_config(square(), &slot.owner).on_page;
        let browsed = (
            on_browser.is_some_and(|on_page| on_page(dropped())),
            readable(),
        );
        let on_pane = factory.pane_config((webview::Kind::Core, square(), None), &slot.owner);
        let taken = on_pane.on_page.is_some_and(|on_page| on_page(dropped()));
        assert_eq!(
            (posted, browsed, (taken, readable())),
            ((false, false), (true, false), (true, true)),
            "a posted drop, a browser drop, a pane drop"
        );
    }

    fn post(
        mock: &MockPlatform,
        slot: &Slot,
        (generation, frame): (u64, &str),
    ) {
        let posted = format!("{}.{generation}:{frame}", slot.owner.token().as_str());
        mock.simulate_ipc(slot.handle.id(), &posted).unwrap();
    }

    enum Page {
        Unowned,
        Current,
        Stale,
    }

    const CASES: &[(&str, Page, bool)] = &[
        ("nobody owns the slot", Page::Unowned, false),
        ("the owner's current page", Page::Current, true),
        (
            "a page left over from the previous pane",
            Page::Stale,
            false,
        ),
    ];

    fn generation_for(
        page: &Page,
        stale: u64,
        current: u64,
    ) -> u64 {
        if matches!(page, Page::Stale) {
            return stale;
        }
        current
    }

    fn delivered(page: &Page) -> bool {
        let mock = Rc::new(MockPlatform::default());
        let (factory, inbox) = factory(&mock);
        let slot = factory.create(request()).unwrap();
        let stale = slot.owner.assign(PaneId::new("old").unwrap());
        let current = slot.owner.assign(PaneId::new("new").unwrap());
        if matches!(page, Page::Unowned) {
            slot.owner.clear();
        }
        let generation = generation_for(page, stale, current);
        post(&mock, &slot, (generation, "hello"));
        inbox.try_recv().is_ok()
    }

    #[test]
    fn only_the_current_page_of_the_owner_is_delivered() {
        for (name, page, expected) in CASES {
            assert_eq!(delivered(page), *expected, "{name}");
        }
    }

    #[test]
    fn a_message_is_delivered_only_with_the_token_of_its_own_view() {
        let mock = Rc::new(MockPlatform::default());
        let (factory, inbox) = factory(&mock);
        let slot = factory.create(request()).unwrap();
        let other = factory.create(request()).unwrap();
        let generation = slot.owner.assign(PaneId::new("p1").unwrap());
        let cases = [
            ("no token", format!("{generation}:hello"), false),
            ("an empty token", format!(".{generation}:hello"), false),
            (
                "another view's token",
                format!("{}.{generation}:hello", other.owner.token().as_str()),
                false,
            ),
            (
                "its own token",
                format!("{}.{generation}:hello", slot.owner.token().as_str()),
                true,
            ),
        ];
        for (name, posted, expected) in cases {
            mock.simulate_ipc(slot.handle.id(), &posted).unwrap();
            assert_eq!(inbox.try_recv().is_ok(), expected, "{name}");
        }
    }

    fn page_message(inbox: &async_channel::Receiver<Inbound>) -> IpcMessage {
        match inbox.try_recv().map(|inbound| inbound.0) {
            Ok(Origin::Page(message)) => message,
            other => panic!("not a page message: {other:?}"),
        }
    }

    #[test]
    fn ipc_is_attributed_to_the_page_generation_of_the_owner() {
        let mock = Rc::new(MockPlatform::default());
        let (factory, inbox) = factory(&mock);
        let slot = factory.create(request()).unwrap();
        let first = slot.owner.assign(PaneId::new("p1").unwrap());
        post(&mock, &slot, (first, "hello"));
        let message = page_message(&inbox);
        assert_eq!(
            (message.pane.as_str(), message.text.as_str()),
            ("p1", "hello"),
            "owner"
        );
        let second = slot.owner.assign(PaneId::new("p2").unwrap());
        post(&mock, &slot, (first, "from the old page"));
        assert!(
            inbox.try_recv().is_err(),
            "the previous pane's page is stale"
        );
        post(&mock, &slot, (second, "again"));
        assert_eq!(page_message(&inbox).pane.as_str(), "p2", "the new page");
    }
}
