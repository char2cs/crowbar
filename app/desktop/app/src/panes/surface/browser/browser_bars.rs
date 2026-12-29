use std::cell::RefCell;
use std::collections::BTreeMap;

use browserbar::BrowserBar;
use gpui::{AnyView, App, AppContext as _, Entity};
use panehost::BrowseAction;
use protocol::PaneId;

use crate::panes::surface::browser::browser_ids::BrowserIds;
use crate::panes::surface::browser::picking_panes::PickingPanes;
use crate::shell::inbox::request::shell_request::ShellRequest;

const CHROME_HEIGHT: f32 = 40.0;

pub(crate) struct BrowserBars {
    ids: BrowserIds,
    bars: RefCell<BTreeMap<PaneId, Entity<BrowserBar>>>,
    picking: PickingPanes,
    requests: async_channel::Sender<ShellRequest>,
}

impl BrowserBars {
    pub(crate) fn new(
        ids: BrowserIds,
        requests: async_channel::Sender<ShellRequest>,
    ) -> Self {
        Self {
            ids,
            bars: RefCell::default(),
            picking: PickingPanes::default(),
            requests,
        }
    }

    pub(crate) fn height(
        &self,
        pane: &PaneId,
    ) -> f32 {
        if self.ids.contains(pane) {
            return CHROME_HEIGHT;
        }
        0.0
    }

    pub(crate) fn view(
        &self,
        pane: &PaneId,
        cx: &mut App,
    ) -> Option<AnyView> {
        let address = self.ids.address(pane)?;
        let existing = self.bars.borrow().get(pane).cloned();
        let bar = existing.unwrap_or_else(|| self.create((pane, &address), cx));
        Some(bar.into())
    }

    pub(crate) fn show_address(
        &self,
        pane: &PaneId,
        address: &str,
        cx: &mut App,
    ) {
        let bar = self.bars.borrow().get(pane).cloned();
        if let Some(bar) = bar {
            bar.update(cx, |bar, cx| bar.set_address(address, cx));
        }
    }

    pub(crate) fn typed_in(
        &self,
        cx: &App,
    ) -> Option<PaneId> {
        let bars = self.bars.borrow();
        let typed = bars
            .iter()
            .find(|(pane, bar)| self.ids.contains(pane) && bar.read(cx).is_in_use());
        typed.map(|(pane, _)| pane.clone())
    }

    pub(crate) fn is_browser(
        &self,
        pane: &PaneId,
    ) -> bool {
        self.ids.contains(pane)
    }

    pub(crate) fn toggle_pick(
        &self,
        pane: &PaneId,
        cx: &mut App,
    ) -> BrowseAction {
        let action = self.picking.toggle(pane);
        self.show_picking(pane, cx);
        action
    }

    pub(crate) fn finish_pick(
        &self,
        pane: &PaneId,
        cx: &mut App,
    ) -> bool {
        let pending = self.picking.finish(pane);
        self.show_picking(pane, cx);
        pending
    }

    fn show_picking(
        &self,
        pane: &PaneId,
        cx: &mut App,
    ) {
        let picking = self.picking.is_picking(pane);
        let bar = self.bars.borrow().get(pane).cloned();
        let Some(bar) = bar else {
            return;
        };
        if picking {
            bar.update(cx, BrowserBar::begin_pick);
            return;
        }
        bar.update(cx, BrowserBar::end_pick);
    }

    fn create(
        &self,
        (pane, address): (&PaneId, &str),
        cx: &mut App,
    ) -> Entity<BrowserBar> {
        let bar = cx.new(BrowserBar::new);
        bar.update(cx, |bar, cx| bar.set_address(address, cx));
        let (requests, owner) = (self.requests.clone(), pane.clone());
        cx.subscribe(&bar, move |_, event: &browserbar::Event, _| {
            forward(&requests, &owner, event);
        })
        .detach();
        self.bars.borrow_mut().insert(pane.clone(), bar.clone());
        bar
    }
}

fn forward(
    requests: &async_channel::Sender<ShellRequest>,
    pane: &PaneId,
    event: &browserbar::Event,
) {
    let request = ShellRequest::Browse {
        pane: pane.clone(),
        event: event.clone(),
    };
    if requests.try_send(request).is_err() {
        tracing::debug!("the shell is closing; an address bar request goes unseen");
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext, point, px};
    use layout::{Command, Layout, PaneInstance, TabId};
    use protocol::{PaneState, PaneTypeId, Params};

    use super::*;

    const FIELD_X: f32 = 600.0;

    fn layout_with_a_browser_at(url: &str) -> Layout {
        let mut layout = Layout::default();
        layout
            .apply(Command::AddTab {
                id: TabId(1),
                title: "t".into(),
                space: layout::SpaceId::default(),
            })
            .unwrap();
        crate::system::test_support::host_chat(&mut layout, TabId(1), None);
        let instance = PaneInstance {
            pane_id: PaneId::new("b1").unwrap(),
            type_id: PaneTypeId::new(browser::BROWSER_PANE_TYPE).unwrap(),
            params: Params::default(),
            state: PaneState::new(serde_json::json!({ "url": url })).unwrap(),
        };
        layout
            .apply(Command::OpenPane {
                tab: TabId(1),
                instance,
                placement: None,
            })
            .unwrap();
        layout
    }

    #[gpui::test]
    fn the_bar_of_a_restored_browser_holds_its_saved_address(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let ids = BrowserIds::default();
        ids.follow(&layout_with_a_browser_at("https://a.test/"));
        let (requests, queue) = async_channel::unbounded();
        let bars = BrowserBars::new(ids, requests);
        let pane = PaneId::new("b1").unwrap();
        let bar = cx.update(|cx| bars.view(&pane, cx)).unwrap();
        let (_, cx) = cx.add_window_view(|_, _| Host(bar));
        cx.run_until_parked();
        let middle = cx.update(|window, _| window.viewport_size().height / 2.0);
        cx.simulate_click(point(px(FIELD_X), middle), Modifiers::none());
        cx.simulate_keystrokes("enter");
        let asked = queue.try_recv().ok();
        let went = match asked {
            Some(ShellRequest::Browse {
                event: browserbar::Event::Go(typed),
                ..
            }) => Some(typed),
            _ => None,
        };
        assert_eq!(went.as_deref(), Some("https://a.test/"));
    }

    struct Host(AnyView);

    impl gpui::Render for Host {
        fn render(
            &mut self,
            _: &mut gpui::Window,
            _: &mut gpui::Context<'_, Self>,
        ) -> impl gpui::IntoElement {
            self.0.clone()
        }
    }

    #[test]
    fn only_browser_panes_reserve_a_chrome_strip() {
        let (requests, _queue) = async_channel::unbounded();
        let bars = BrowserBars::new(BrowserIds::default(), requests);
        assert!((bars.height(&PaneId::new("p1").unwrap())).abs() < f32::EPSILON);
    }
}
