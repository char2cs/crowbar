use std::cell::{Cell, RefCell};
use std::collections::HashMap;
use std::path::PathBuf;

use crate::backend::mock::call::Call;
use crate::backend::platform::Platform;
use crate::backend::view_driver::view_capture::{Captured, Revealed};
use crate::error::{Error, Result};
use crate::hosted_page::view::Id;
use crate::hosted_page::view::IpcHandler;
use crate::hosted_page::view::{PageEvent, PageHandler};

type Reply = Box<dyn Fn(String) + Send>;

#[derive(Default)]
pub struct MockPlatform {
    pub(crate) calls: RefCell<Vec<Call>>,
    pub(crate) live: RefCell<HashMap<Id, IpcHandler>>,
    pub(crate) pages: RefCell<HashMap<Id, PageHandler>>,
    pub(crate) started: RefCell<HashMap<Id, String>>,
    pub(crate) fail_next_create: Cell<bool>,
    pub(crate) fail_next_reparent: Cell<bool>,
    pub(crate) chosen: RefCell<Vec<PathBuf>>,
    pub(crate) picked: RefCell<Option<Vec<usize>>>,
    pub(crate) pressed: Cell<Option<usize>>,
    pub(crate) asked: RefCell<HashMap<Id, Reply>>,
    pub(crate) captures: RefCell<HashMap<Id, Captured>>,
    pub(crate) reveals: RefCell<HashMap<Id, Revealed>>,
}

impl std::fmt::Debug for MockPlatform {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("MockPlatform")
            .field("calls", &self.calls)
            .finish_non_exhaustive()
    }
}

impl MockPlatform {
    #[must_use]
    pub fn calls(&self) -> Vec<Call> {
        self.calls.borrow().clone()
    }

    #[must_use]
    pub fn live_views(&self) -> Vec<Id> {
        let mut ids: Vec<Id> = self.live.borrow().keys().copied().collect();
        ids.sort();
        ids
    }

    pub fn fail_next_create(&self) {
        self.fail_next_create.set(true);
    }

    pub fn choose_paths(
        &self,
        paths: Vec<PathBuf>,
    ) {
        self.chosen.replace(paths);
    }

    pub fn pick_entry(
        &self,
        path: Vec<usize>,
    ) {
        self.picked.replace(Some(path));
    }

    pub fn press_button(
        &self,
        button: usize,
    ) {
        self.pressed.set(Some(button));
    }

    pub fn simulate_ipc(
        &self,
        id: Id,
        text: &str,
    ) -> Result<()> {
        let handler = self
            .live
            .borrow()
            .get(&id)
            .cloned()
            .ok_or(Error::UnknownWebView(id))?;
        handler(text.to_owned());
        Ok(())
    }

    pub fn simulate_page(
        &self,
        id: Id,
        event: PageEvent,
    ) -> Result<bool> {
        let handler = self
            .pages
            .borrow()
            .get(&id)
            .cloned()
            .ok_or(Error::UnknownWebView(id))?;
        Ok(handler(event))
    }

    pub fn answer(
        &self,
        id: Id,
        text: &str,
    ) -> Result<()> {
        let reply = self.asked.borrow_mut().remove(&id);
        reply.ok_or(Error::UnknownWebView(id))?(text.to_owned());
        Ok(())
    }

    pub(crate) fn require_live(
        &self,
        id: Id,
    ) -> Result<()> {
        if self.live.borrow().contains_key(&id) {
            return Ok(());
        }
        Err(Error::UnknownWebView(id))
    }

    pub(crate) fn record(
        &self,
        call: Call,
    ) {
        self.calls.borrow_mut().push(call);
    }
}

impl Platform for MockPlatform {}

#[cfg(test)]
mod tests {
    use std::sync::{Arc, Mutex};

    use super::*;
    use crate::backend::view_driver::page_control::PageControl;
    use crate::backend::view_driver::view_layout::ViewLayout;
    use crate::backend::view_driver::view_lifecycle::ViewLifecycle;
    use crate::hosted_page::view::Bounds;
    use crate::hosted_page::view::Config;
    use crate::hosted_page::view::Kind;
    use crate::hosted_page::view::ParentWindow;
    use crate::hosted_page::view::Placement;
    use crate::hosted_page::view::Visibility;

    fn rect(
        x: f64,
        y: f64,
        width: f64,
        height: f64,
    ) -> Bounds {
        Bounds {
            x,
            y,
            width,
            height,
        }
    }

    fn config(on_ipc: IpcHandler) -> Config {
        Config {
            url: "crowbar://local/".into(),
            bounds: rect(0.0, 0.0, 10.0, 10.0),
            kind: Kind::Core,
            visibility: Visibility::Shown,
            background: None,
            initialization_script: None,
            on_ipc,
            on_page: None,
        }
    }

    #[test]
    fn records_the_life_of_a_view() {
        let mock = MockPlatform::default();
        let id = Id(1);
        mock.create(id, ParentWindow::X11(9), config(Arc::new(|_| {})))
            .unwrap();
        mock.set_visibility(id, Visibility::Hidden).unwrap();
        mock.destroy(id).unwrap();
        let kinds: Vec<&str> = mock
            .calls()
            .iter()
            .map(|call| match call {
                Call::Create { .. } => "create",
                Call::SetVisibility { .. } => "visibility",
                Call::Destroy { .. } => "destroy",
                _ => "other",
            })
            .collect();
        assert_eq!(kinds, ["create", "visibility", "destroy"], "order");
        assert!(mock.live_views().is_empty(), "nothing alive");
    }

    type Operation = fn(&MockPlatform, Id) -> Result<()>;

    const CASES: &[(&str, Operation)] = &[
        ("eval", |mock, id| mock.eval(id, "1")),
        ("navigate", |mock, id| mock.navigate(id, "x")),
        ("bounds", |mock, id| {
            mock.place(id, Placement::whole(rect(0.0, 0.0, 1.0, 1.0)))
        }),
        ("destroy", |mock, id| mock.destroy(id)),
        ("ipc", |mock, id| mock.simulate_ipc(id, "x")),
        ("page", |mock, id| {
            mock.simulate_page(id, PageEvent::Pressed).map(drop)
        }),
    ];

    #[test]
    fn unknown_views_are_errors() {
        let mock = MockPlatform::default();
        for (name, operation) in CASES {
            assert!(
                matches!(operation(&mock, Id(5)), Err(Error::UnknownWebView(_))),
                "{name}"
            );
        }
    }

    #[test]
    fn ipc_reaches_the_handler_of_the_right_view() {
        let mock = MockPlatform::default();
        let seen = Arc::new(Mutex::new(Vec::new()));
        let sink = Arc::clone(&seen);
        mock.create(
            Id(1),
            ParentWindow::X11(1),
            config(Arc::new(move |text| sink.lock().unwrap().push(text))),
        )
        .unwrap();
        mock.create(Id(2), ParentWindow::X11(1), config(Arc::new(|_| {})))
            .unwrap();
        mock.simulate_ipc(Id(1), "hello").unwrap();
        mock.simulate_ipc(Id(2), "ignored").unwrap();
        assert_eq!(
            *seen.lock().unwrap(),
            ["hello"],
            "only view 1 saw its message"
        );
    }

    #[test]
    fn a_page_event_reaches_the_page_handler_of_its_view_until_the_view_is_gone() {
        let mock = MockPlatform::default();
        let mut with_page = config(Arc::new(|_| {}));
        with_page.on_page = Some(Arc::new(|event| event == PageEvent::Pressed));
        mock.create(Id(1), ParentWindow::X11(1), with_page).unwrap();
        let answers = (
            mock.simulate_page(Id(1), PageEvent::Pressed).unwrap(),
            mock.simulate_page(Id(1), PageEvent::Title("t".into()))
                .unwrap(),
        );
        mock.destroy(Id(1)).unwrap();
        let gone = mock.simulate_page(Id(1), PageEvent::Pressed).is_err();
        assert_eq!((answers, gone), ((true, false), true));
    }

    #[test]
    fn a_create_can_be_made_to_fail_once() {
        let mock = MockPlatform::default();
        mock.fail_next_create();
        assert!(
            mock.create(Id(1), ParentWindow::X11(1), config(Arc::new(|_| {})))
                .is_err(),
            "first fails"
        );
        assert!(
            mock.create(Id(1), ParentWindow::X11(1), config(Arc::new(|_| {})))
                .is_ok(),
            "second works"
        );
    }
}
