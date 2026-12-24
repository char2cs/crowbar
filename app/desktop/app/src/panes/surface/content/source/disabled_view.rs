use std::cell::RefCell;
use std::collections::BTreeMap;
use std::rc::Rc;

use gpui::{AnyElement, App, IntoElement, ParentElement, SharedString, Styled, Window, div};
use layout::{Layout, Tab};
use protocol::PaneId;
use settings::PageId;
use store::extensions::Standing;
use ui::{Button, ButtonSize, ButtonVariant, Surface, Theme, spacing, text_size};

use crate::panes::surface::kinds::extension::extension_view::params::{marks_view, owner_of};
use crate::shell::inbox::request::shell_request::ShellRequest;

const PAGE_PREFIX: &str = "extension-";

type Standings = Rc<dyn Fn(&str, &str) -> Option<Standing>>;

type Held = BTreeMap<PaneId, (String, String)>;

pub(crate) struct DisabledView {
    standings: Standings,
    held: RefCell<Held>,
    requests: async_channel::Sender<ShellRequest>,
}

pub(crate) fn settings_page(extension: &str) -> PageId {
    PageId::new(format!("{PAGE_PREFIX}{extension}"))
}

impl DisabledView {
    fn new(
        standings: Standings,
        requests: async_channel::Sender<ShellRequest>,
    ) -> Self {
        Self {
            standings,
            held: RefCell::default(),
            requests,
        }
    }

    pub(crate) fn of_store(
        data: &Rc<store::Store>,
        requests: async_channel::Sender<ShellRequest>,
    ) -> Self {
        let reading = Rc::clone(data);
        let standings = Rc::new(move |space: &str, extension: &str| {
            reading.extension_standing(space, extension)
        });
        Self::new(standings, requests)
    }

    pub(super) fn unwatched() -> Self {
        Self::new(Rc::new(|_, _| None), async_channel::unbounded().0)
    }

    pub(super) fn follow(
        &self,
        layout: &Layout,
    ) {
        *self.held.borrow_mut() = views_in(layout);
    }

    pub(super) fn is_off(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.off(pane).is_some()
    }

    pub(super) fn view(
        &self,
        pane: &PaneId,
        window: &Window,
        cx: &App,
    ) -> Option<AnyElement> {
        let (extension, standing) = self.off(pane)?;
        let palette = Theme::of(window, cx).palette(Surface::Window);
        let requests = self.requests.clone();
        let id = SharedString::from(format!("disabled-view-{pane}"));
        let open = Button::new(id, "Open settings")
            .variant(ButtonVariant::Outline)
            .size(ButtonSize::Sm)
            .on_click(move |_, _, _| ask_settings(&requests, &extension));
        let line = div()
            .text_size(text_size::SM)
            .text_color(palette.muted_foreground())
            .child(format!("{} is off", standing.name));
        let page = div()
            .size_full()
            .flex()
            .flex_col()
            .items_center()
            .justify_center()
            .gap(spacing::STEP_3)
            .font_family(Theme::of(window, cx).ui_family());
        Some(page.child(line).child(open).into_any_element())
    }

    fn off(
        &self,
        pane: &PaneId,
    ) -> Option<(String, Standing)> {
        let held = self.held.borrow();
        let (space, extension) = held.get(pane)?;
        let standing = (self.standings)(space, extension)?;
        (!standing.on).then(|| (extension.clone(), standing))
    }
}

fn views_in(layout: &Layout) -> Held {
    let tabs = layout.tabs().iter();
    let panes = tabs.flat_map(|tab| tab.pane_ids().into_iter().map(move |pane| (tab, pane)));
    panes
        .filter_map(|(tab, pane)| Some((pane.clone(), view_owner(layout, tab, &pane)?)))
        .collect()
}

fn view_owner(
    layout: &Layout,
    tab: &Tab,
    pane: &PaneId,
) -> Option<(String, String)> {
    let instance = layout
        .pane(pane)
        .filter(|found| marks_view(&found.params))?;
    let extension = owner_of(&instance.params)?;
    Some((tab.space().to_owned(), extension.to_owned()))
}

fn ask_settings(
    requests: &async_channel::Sender<ShellRequest>,
    extension: &str,
) {
    let request = ShellRequest::ExtensionSettings(extension.to_owned());
    if requests.try_send(request).is_err() {
        tracing::debug!("the shell is closing; a request for settings goes unseen");
    }
}

ui::opaque_debug!(DisabledView);

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, VisualTestContext};
    use layout::{Command, PaneInstance, SpaceId, TabId};
    use panehost::{ExtensionView, ViewScope};
    use protocol::{PaneState, PaneTypeId, Params};

    use super::*;
    use crate::panes::surface::kinds::extension::extension_view::params::{
        folder_view, thread_view,
    };

    fn marked(extension: &str) -> Params {
        Params::default()
            .with("folderId", "f1")
            .unwrap()
            .with("extension", extension)
            .unwrap()
            .with("view", "board")
            .unwrap()
    }

    fn instance(
        name: &str,
        type_id: &str,
        params: Params,
    ) -> PaneInstance {
        PaneInstance {
            pane_id: PaneId::new(name).unwrap(),
            type_id: PaneTypeId::new(type_id).unwrap(),
            params,
            state: PaneState::default(),
        }
    }

    fn panes() -> Layout {
        let plain = Params::default().with("threadId", "t1").unwrap();
        let held = [
            instance("a", "core.folder", marked("dw")),
            instance("b", "core.chat", plain),
            instance("c", "core.folder", marked("other")),
            instance("d", "core.chat", marked("dw")),
        ];
        let space = SpaceId::new("s");
        let mut layout = Layout::default();
        let add = Command::AddTab {
            id: TabId(1),
            title: String::new(),
            space,
        };
        layout.apply(add).unwrap();
        place_all(&mut layout, held);
        layout
    }

    fn place_all(
        layout: &mut Layout,
        held: [PaneInstance; 4],
    ) {
        for instance in held {
            place(layout, instance);
        }
    }

    fn place(
        layout: &mut Layout,
        instance: PaneInstance,
    ) {
        let open = Command::OpenPane {
            tab: TabId(1),
            instance,
            placement: None,
        };
        layout.apply(open).unwrap();
    }

    fn views(standing: Option<&Standing>) -> DisabledView {
        let known = standing.cloned();
        let standings: Standings = Rc::new(move |space, extension| {
            let asked = space == "s" && extension == "dw";
            known.clone().filter(|_| asked)
        });
        let views = DisabledView::new(standings, async_channel::unbounded().0);
        views.follow(&panes());
        views
    }

    fn on() -> Standing {
        Standing {
            name: "Deterministic Workflows".into(),
            on: true,
        }
    }

    fn off() -> Standing {
        Standing { on: false, ..on() }
    }

    fn off_panes(views: &DisabledView) -> Vec<bool> {
        let ids = ["a", "b", "c", "d"].map(|id| PaneId::new(id).unwrap());
        ids.iter().map(|pane| views.is_off(pane)).collect()
    }

    #[test]
    fn only_a_view_of_an_extension_that_is_off_is_drawn_as_disabled() {
        let cases = [
            ("owner off", Some(off()), vec![true, false, false, true]),
            ("owner on", Some(on()), vec![false; 4]),
            ("owner unknown", None, vec![false; 4]),
        ];
        for (name, held, expected) in cases {
            assert_eq!(off_panes(&views(held.as_ref())), expected, "{name}");
        }
    }

    #[gpui::test]
    fn the_disabled_pane_says_what_is_off_and_asks_for_the_extensions_settings(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        let views = views(Some(&off()));
        let (a, b) = (PaneId::new("a").unwrap(), PaneId::new("b").unwrap());
        let window = cx.add_empty_window();
        let drawn = window.update(|window, cx| {
            let drawn = |pane| views.view(pane, window, cx).is_some();
            (drawn(&a), drawn(&b))
        });
        assert_eq!(drawn, (true, false));
        let (sender, receiver) = async_channel::unbounded();
        ask_settings(&sender, "dw");
        let asked = receiver.try_recv().unwrap();
        assert_eq!(asked, ShellRequest::ExtensionSettings("dw".into()));
    }

    fn sample_views() -> Layout {
        let sample = |id: &str, scope| ExtensionView {
            extension: protocol::ExtensionId::new("workflow").unwrap(),
            id: id.to_owned(),
            entry: format!("ui/index.html#{id}"),
            scope,
        };
        let board = folder_view("f1", &sample("board", ViewScope::Folder)).unwrap();
        let task = thread_view("t1", &sample("task", ViewScope::Thread)).unwrap();
        let mut layout = Layout::default();
        let add = Command::AddTab {
            id: TabId(1),
            title: String::new(),
            space: SpaceId::new("s"),
        };
        layout.apply(add).unwrap();
        place(&mut layout, instance("board", "core.folder", board));
        place(&mut layout, instance("task", "core.chat", task));
        layout
    }

    #[gpui::test]
    fn the_extkit_sample_s_folder_and_thread_views_are_disabled_with_their_owner(
        cx: &mut TestAppContext
    ) {
        cx.update(|cx| ui::init(cx).unwrap());
        let layout = sample_views();
        let standing = |on| Standing {
            name: "Workflow".into(),
            on,
        };
        let state = Rc::new(RefCell::new(standing(false)));
        let held = Rc::clone(&state);
        let standings: Standings = Rc::new(move |space, extension| {
            (space == "s" && extension == "workflow").then(|| held.borrow().clone())
        });
        let views = DisabledView::new(standings, async_channel::unbounded().0);
        views.follow(&layout);
        let ids = ["board", "task"].map(|id| PaneId::new(id).unwrap());
        let window = cx.add_empty_window();
        let drawn = |views: &DisabledView, cx: &mut VisualTestContext| {
            ids.iter()
                .map(|pane| cx.update(|window, cx| views.view(pane, window, cx).is_some()))
                .collect::<Vec<_>>()
        };
        assert_eq!(drawn(&views, window), [true, true], "owner off");
        *state.borrow_mut() = standing(true);
        assert_eq!(drawn(&views, window), [false, false], "owner on again");
    }

    #[test]
    fn an_extension_s_settings_page_is_the_page_the_schema_draws_for_it() {
        let spec = settings::ExtensionSpec::new("dw", "Deterministic Workflows");
        let schema = settings::schema_with_extensions(&[spec]).unwrap();
        let drawn = schema
            .pages()
            .iter()
            .any(|page| *page.id() == settings_page("dw"));
        assert!(drawn);
    }
}
