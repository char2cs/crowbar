use std::cell::RefCell;
use std::collections::BTreeMap;
use std::rc::Rc;

use gpui::{App, Entity, Window};
use layout::{Layout, Tab};
use protocol::{PaneId, PaneTypeId};
use settings::PageId;
use settingsview::SettingsView;

use crate::error::Result;
use crate::shell::shell_view::settings::settings_webviews::SettingsWebviews;

pub(crate) const SETTINGS: &str = PaneTypeId::SETTINGS;

pub(crate) type BuildSettings = Rc<dyn Fn(&mut Window, &mut App) -> Option<Entity<SettingsView>>>;

type Views = BTreeMap<PaneId, Option<Entity<SettingsView>>>;

pub(crate) fn settings_type() -> Result<PaneTypeId> {
    Ok(PaneTypeId::new(SETTINGS)?)
}

pub(crate) fn settings_of(
    layout: &Layout,
    space: &str,
) -> Option<PaneId> {
    let tabs = layout.tabs().iter().filter(|tab| tab.space() == space);
    let mut panes = tabs.flat_map(Tab::pane_ids);
    panes.find(|pane| is_settings(layout, pane))
}

pub(crate) fn is_settings(
    layout: &Layout,
    pane: &PaneId,
) -> bool {
    let found = layout.pane(pane);
    found.is_some_and(|instance| instance.type_id.is_settings())
}

pub(crate) struct SettingsPanes {
    build: BuildSettings,
    webviews: Rc<SettingsWebviews>,
    views: RefCell<Views>,
    asked: RefCell<BTreeMap<PaneId, PageId>>,
    focused: RefCell<Option<PaneId>>,
    taking: RefCell<Option<PaneId>>,
}

impl SettingsPanes {
    pub(crate) fn new(
        build: BuildSettings,
        webviews: Rc<SettingsWebviews>,
    ) -> Self {
        Self {
            build,
            webviews,
            views: RefCell::default(),
            asked: RefCell::default(),
            focused: RefCell::default(),
            taking: RefCell::default(),
        }
    }

    pub(crate) fn follow(
        &self,
        layout: &Layout,
        space: &str,
    ) {
        let mut views = self.views.borrow_mut();
        let open = settings_in(layout);
        views.retain(|pane, _| open.contains(pane));
        for pane in open {
            views.entry(pane).or_default();
        }
        self.asked
            .borrow_mut()
            .retain(|pane, _| views.contains_key(pane));
        let focused = layout.showing(space).and_then(Tab::focused).cloned();
        if self.focused.replace(focused.clone()) != focused {
            *self.taking.borrow_mut() = focused.filter(|pane| views.contains_key(pane));
        }
    }

    #[cfg(feature = "automation")]
    pub(crate) fn created(
        &self,
        pane: &PaneId,
    ) -> Option<Entity<SettingsView>> {
        self.views.borrow().get(pane).cloned().flatten()
    }

    pub(crate) fn webview_pane(
        &self,
        layout: &Layout,
        space: &str,
    ) -> Option<panehost::VisiblePane> {
        let tab = layout.showing(space)?;
        let showing = tab.pane_ids().iter().any(|pane| is_settings(layout, pane));
        showing.then(|| self.webviews.visible())?
    }

    pub(crate) fn contains(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.views.borrow().contains_key(pane)
    }

    pub(crate) fn view(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) -> Option<Entity<SettingsView>> {
        let known = self.views.borrow().get(pane).cloned()?;
        let view = match known {
            Some(view) => view,
            None => self.create(pane, window, cx)?,
        };
        if self.taking.borrow().as_ref() == Some(pane) {
            self.focus(pane, window, cx);
        }
        Some(view)
    }

    pub(crate) fn focus(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) {
        let Some(known) = self.views.borrow().get(pane).cloned() else {
            return;
        };
        let Some(view) = known else {
            *self.taking.borrow_mut() = Some(pane.clone());
            return;
        };
        self.taking.take();
        view.update(cx, |view, cx| view.focus(window, cx));
    }

    pub(crate) fn show_page(
        &self,
        pane: &PaneId,
        page: PageId,
        cx: &mut App,
    ) {
        let Some(known) = self.views.borrow().get(pane).cloned() else {
            return;
        };
        match known {
            Some(view) => view.update(cx, |view, cx| view.show_page(&page, cx)),
            None => drop(self.asked.borrow_mut().insert(pane.clone(), page)),
        }
    }

    fn create(
        &self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut App,
    ) -> Option<Entity<SettingsView>> {
        let view = (self.build)(window, cx)?;
        self.views
            .borrow_mut()
            .insert(pane.clone(), Some(view.clone()));
        let asked = self.asked.borrow_mut().remove(pane);
        if let Some(page) = asked {
            self.show_page(pane, page, cx);
        }
        Some(view)
    }
}

fn settings_in(layout: &Layout) -> Vec<PaneId> {
    let panes = layout.tabs().iter().flat_map(Tab::pane_ids);
    panes.filter(|pane| is_settings(layout, pane)).collect()
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;

    use gpui::{AppContext as _, TestAppContext};
    use layout::{Command, PaneInstance, SpaceId, TabId};
    use protocol::{PaneState, Params};
    use settings::{FakeBackend, default_schema};
    use settingsview::ViewConfig;

    use super::*;

    fn counting(built: &Rc<Cell<u32>>) -> BuildSettings {
        let built = Rc::clone(built);
        Rc::new(move |window, cx| {
            built.set(built.get() + 1);
            Some(fake_view(window, cx))
        })
    }

    fn fake_view(
        window: &mut Window,
        cx: &mut App,
    ) -> Entity<SettingsView> {
        let backend = Rc::new(FakeBackend::default());
        let config = ViewConfig::new(default_schema().unwrap(), Rc::clone(&backend) as _, backend);
        cx.new(|cx| SettingsView::new(config, window, cx))
    }

    fn holding_settings(pane: &PaneId) -> Layout {
        let mut layout = Layout::default();
        let add = Command::AddTab {
            id: TabId(1),
            title: String::new(),
            space: SpaceId::default(),
        };
        let instance = PaneInstance {
            pane_id: pane.clone(),
            type_id: PaneTypeId::new(SETTINGS).unwrap(),
            params: Params::default(),
            state: PaneState::default(),
        };
        let open = Command::OpenPane {
            tab: TabId(1),
            instance,
            placement: None,
        };
        layout.apply(add).unwrap();
        layout.apply(open).unwrap();
        layout
    }

    #[gpui::test]
    fn a_view_is_built_once_on_first_draw_and_dropped_with_its_pane(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let (_root, cx) = cx.add_window_view(|_, _| gpui::Empty);
        let built = Rc::new(Cell::new(0));
        let panes = SettingsPanes::new(
            counting(&built),
            Rc::new(SettingsWebviews::new(async_channel::unbounded().0)),
        );
        let pane = PaneId::new("s1").unwrap();
        panes.follow(&holding_settings(&pane), "");
        assert_eq!((panes.contains(&pane), built.get()), (true, 0));
        let first = cx.update(|window, cx| panes.view(&pane, window, cx));
        let second = cx.update(|window, cx| panes.view(&pane, window, cx));
        assert_eq!(
            first.map(|view| view.entity_id()),
            second.map(|view| view.entity_id())
        );
        assert_eq!(built.get(), 1);
        panes.follow(&Layout::default(), "");
        assert!(!panes.contains(&pane));
        assert!(
            cx.update(|window, cx| panes.view(&pane, window, cx))
                .is_none()
        );
    }
}
