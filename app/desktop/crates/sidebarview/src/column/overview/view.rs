use gpui::prelude::FluentBuilder as _;
use gpui::{
    AnyElement, ClickEvent, Context, Div, Hsla, InteractiveElement, IntoElement, ParentElement,
    ScrollHandle, StatefulInteractiveElement, Styled, Window, div, px,
};
use sidebar::{Intent, Mode};
use ui::{IconName, Theme};

use crate::column::overview::host::action_row;
use crate::column::overview::search::no_matches;
use crate::column::overview::{Overview, Shares};
use crate::panels::skeleton_rows;
use crate::sidebar::Sidebar;

const SKELETON_MARGIN: f32 = 24.0;
const NEW_SPACE: (&str, IconName, &str) = ("overview-new", IconName::Plus, "New space");

impl Sidebar {
    pub(crate) fn overview_view(
        &mut self,
        (width, ground): (f32, Hsla),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let slot = self.mode_slot(width, window, cx);
        let mode = self.shown_mode();
        let shares = self.overview_shares().unwrap_or(Shares(0.0));
        let content = self.overview_content(width, window, cx);
        let alpha = match mode {
            Mode::Chats => 1.0,
            Mode::Files | Mode::Extension(_) => shares.view_alpha(),
        };
        let leaving = (mode != Mode::Chats && alpha < 1.0)
            .then(|| self.leaving_mode((mode.clone(), ground), 1.0 - alpha, (window, cx)));
        let stack = div()
            .relative()
            .flex()
            .flex_col()
            .flex_1()
            .min_h_0()
            .children(leaving)
            .child(
                layer()
                    .opacity(alpha * self.overview_fade(cx))
                    .child(content),
            );
        div()
            .flex()
            .flex_col()
            .flex_1()
            .min_h_0()
            .child(slot)
            .child(stack)
            .into_any_element()
    }

    pub(crate) fn over_footer(
        &self,
        row: Div,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let Some(shares) = self.overview_shares() else {
            return row.into_any_element();
        };
        div()
            .relative()
            .flex_none()
            .child(row.opacity(shares.modes_alpha()))
            .child(self.new_space_foot(shares, window, cx))
            .into_any_element()
    }

    fn new_space_foot(
        &self,
        shares: Shares,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) -> Div {
        let open = self.is_overview_open();
        let start = cx.listener(|this, _: &ClickEvent, window, cx| {
            this.apply(Intent::StartCreateSpace, window, cx);
        });
        let row =
            action_row(NEW_SPACE, &Theme::of(window, cx)).when(open, |row| row.on_click(start));
        let foot = layer()
            .absolute()
            .inset_0()
            .justify_center()
            .opacity(shares.find_alpha())
            .child(row);
        if !open {
            return foot;
        }
        Self::window_ground(foot.occlude(), cx)
    }

    fn leaving_mode(
        &mut self,
        mode: (Mode, Hsla),
        alpha: f32,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) -> AnyElement {
        let panel = self.mode_panel(mode, window, cx);
        div()
            .absolute()
            .inset_0()
            .opacity(alpha)
            .child(panel)
            .into_any_element()
    }

    fn overview_content(
        &mut self,
        width: f32,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        self.note_list(None);
        let view = self.overview.as_ref();
        let found = view.and_then(|view| {
            let shown = (view.search.hits()?, view.search.chosen());
            Some((shown, view.hits_scroll()))
        });
        if let Some(((hits, chosen), scroll)) = found {
            let shown = (!hits.is_empty()).then(|| scroll.0.borrow().base_handle.clone());
            self.note_list(shown);
            let list = Self::hit_list((hits, chosen), &scroll, cx);
            return list.unwrap_or_else(|| no_matches(&Theme::of(window, cx)));
        }
        if self.waits_for_spaces(self.data.shown_host().as_ref()) {
            return skeleton_rows(width - SKELETON_MARGIN).into_any_element();
        }
        self.keep_moving(window);
        let active = self.data.active_project();
        let listed = self.listed();
        let current = listed
            .iter()
            .find(|(project, _)| Some(&project.id) == active.as_ref());
        let Some(space) = current else {
            return self.lone_tail(width, cx);
        };
        let handle = self.scrolls.of_space(&space.0.id);
        self.note_list(Some(handle));
        self.space_panel(space, width, (window, cx))
    }

    fn note_list(
        &mut self,
        drawn: Option<ScrollHandle>,
    ) {
        if let Some(overview) = self.overview.as_mut() {
            overview.list = drawn;
        }
    }

    fn lone_tail(
        &mut self,
        width: f32,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let tail = self.tail_view(width, cx);
        let handle = self.overview.as_ref().map(Overview::lone_scroll);
        self.note_list(handle.clone());
        let dip = self.overview_dip(cx);
        let list = div().flex().flex_col().relative().top(px(dip)).child(tail);
        ui::ScrollArea::new("overview-lone", &handle.unwrap_or_default(), list).into_any_element()
    }
}

fn layer() -> Div {
    div().flex().flex_col().flex_1().min_h_0()
}

#[cfg(test)]
mod tests {
    use gpui::VisualTestContext;
    use sidebar::{Mode, Visibility};
    use ui::Motion;

    use crate::test_support::prelude::*;
    use crate::test_support::press;

    fn still(cx: &mut VisualTestContext) {
        cx.update(|_, cx| cx.set_global(Motion::reduced()));
    }

    #[gpui::test]
    fn an_offline_host_offers_retry_and_an_empty_one_says_so(cx: &mut TestAppContext) {
        let cases = [
            (DemoShell::showing_down_host(), true),
            (DemoShell::empty(), false),
        ];
        for (data, offline) in cases {
            let (_, _, cx) = open(&mut *cx, data);
            still(cx);
            press(cx, "space-button");
            assert!(cx.debug_bounds("overview-host-note").is_some(), "{offline}");
            let retry = cx.debug_bounds("overview-retry").is_some();
            assert_eq!(retry, offline);
            assert!(cx.debug_bounds("space-row-inv").is_none(), "{offline}");
            assert!(cx.debug_bounds("sidebar-skeleton").is_none(), "{offline}");
        }
    }

    #[gpui::test]
    fn files_and_changes_give_way_to_the_chats_tree_and_come_back(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        still(cx);
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        cx.run_until_parked();
        press(cx, "space-button");
        assert!(cx.debug_bounds("space-row-inv").is_some(), "the chats tree");
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.mode.clone()),
            Mode::Files
        );
        press(cx, "space-button");
        assert!(cx.debug_bounds("space-row-inv").is_none());
        assert!(sidebar.read_with(cx, |this, _| this.panel.visibility() == Visibility::Open));
    }
}
