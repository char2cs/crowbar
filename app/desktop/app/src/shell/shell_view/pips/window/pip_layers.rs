use gpui::{
    App, Context, Div, IntoElement, ParentElement, Render, Styled, WeakEntity, Window, div,
};
use layout::TabId;
use ui::{Portal, layer};

use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::panel::overlays::layers::layer as cover;

pub(crate) struct PipLayers {
    shell: WeakEntity<ShellView>,
    tab: TabId,
}

impl PipLayers {
    pub(crate) const fn new(
        shell: WeakEntity<ShellView>,
        tab: TabId,
    ) -> Self {
        Self { shell, tab }
    }
}

impl Render for PipLayers {
    fn render(
        &mut self,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let seat = Seat::Pinned(self.tab);
        let layers = self
            .shell
            .upgrade()
            .and_then(|shell| shell.update(cx, |shell, cx| shell.floating(seat, cx)));
        div().absolute().inset_0().children(layers)
    }
}

impl ShellView {
    pub(crate) fn floating(
        &self,
        seat: Seat,
        cx: &mut Context<'_, Self>,
    ) -> Option<Portal> {
        let modal = self.modal_open_in(seat, cx);
        let shown = modal || seat == Seat::Main && self.floats_in_main(cx);
        if !shown {
            return None;
        }
        let shell = cx.entity();
        let portal = Portal::cover("shell-layers", move |_, cx| shell.read(cx).layers(seat, cx));
        let portal = portal.priority(layer::MODAL);
        if !modal {
            return Some(portal);
        }
        Some(portal.float(ui::Float::Modal))
    }

    fn floats_in_main(
        &self,
        cx: &App,
    ) -> bool {
        self.readout.view.is_some() || self.floats_toasts(cx)
    }

    fn modal_open_in(
        &self,
        seat: Seat,
        cx: &App,
    ) -> bool {
        let own = self.prompt_seats().contains(&seat);
        let carded = self.new_thread.is_some() || self.pane_modal.is_some();
        own || seat == Seat::Main && (carded || self.app_modal_open(cx))
    }

    fn layers(
        &self,
        seat: Seat,
        cx: &App,
    ) -> Div {
        let gate = Some(&self.startup).filter(|gate| gate.read(cx).covers());
        let prompts = div()
            .relative()
            .size_full()
            .children(self.prompt_layers(seat));
        if seat != Seat::Main {
            return prompts;
        }
        div()
            .relative()
            .size_full()
            .children(gate.is_none().then(|| self.dialog_layers(prompts)))
            .children(cover(gate))
            .children(self.readout.view.clone().map(solid))
            .children(cover(self.backend.crash.as_ref().map(|(panel, _)| panel)))
            .children(self.floats_toasts(cx).then(|| self.notices.clone()))
    }
}

fn solid(content: impl IntoElement) -> ui::Shaped {
    ui::Shaped::solid(content, gpui::px(0.0))
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, VisualTestContext};
    use layout::TabId;
    use protocol::PaneId;

    use crate::shell::shell_view::pips::test_support::{act_in, float, tabs, with_two_tabs};
    use crate::shell::shell_view::test_support::Opened;

    fn first_pane(
        opened: &Opened,
        tab: TabId,
    ) -> PaneId {
        let pane = opened.shell.read_with(&opened.window, |shell, _| {
            let held = shell.state.layout().tab(tab)?;
            held.pane_ids().first().cloned()
        });
        pane.expect("a pane")
    }

    fn pictured(
        opened: &mut Opened,
        pip: &mut VisualTestContext,
    ) -> Vec<bool> {
        for view in opened.mock.live_views() {
            let shot = webview::Snapshot::new((1, 1), vec![0, 0, 0, 255]);
            opened.mock.answer_capture(view, shot).unwrap_or_default();
        }
        pip.run_until_parked();
        pip.update(|window, cx| {
            window.draw(cx).clear(cx);
            window.simulate_next_frame(cx);
        });
        pip.run_until_parked();
        opened.shell.read_with(&opened.window, |shell, _| {
            let pages = shell.state.frozen_pages();
            pages.iter().map(|page| page.settled).collect()
        })
    }

    #[gpui::test]
    fn a_dialog_asked_for_in_a_floating_window_opens_in_it(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        let pane = first_pane(&opened, tab);
        act_in(&opened.shell, &mut pip, |shell, window, cx| {
            shell.ask_rename((&pane, "Chat"), window, cx);
        });
        pip.run_until_parked();
        assert!(
            pip.debug_bounds("ui-dialog").is_some(),
            "in the floating window"
        );
        assert!(
            opened.window.debug_bounds("ui-dialog").is_none(),
            "not in the main one"
        );
        let settled = pictured(&mut opened, &mut pip);
        assert_eq!(settled, [true], "the page under it froze once pictured");
        pip.simulate_keystrokes("escape");
        pip.run_until_parked();
        assert!(pip.debug_bounds("ui-dialog").is_none(), "closed from there");
    }

    #[gpui::test]
    fn a_dialog_for_a_docked_pane_opens_in_the_main_window_while_a_floating_one_is_keyed(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let [floated, docked] = [tabs(&opened)[0], tabs(&opened)[1]];
        let mut pip = float(&mut opened, floated);
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        let pane = first_pane(&opened, docked);
        let shell = opened.shell.clone();
        act_in(&shell, &mut opened.window, |shell, window, cx| {
            shell.ask_rename((&pane, "Chat"), window, cx);
        });
        pip.run_until_parked();
        assert!(
            opened.window.debug_bounds("ui-dialog").is_some(),
            "in the main window"
        );
        assert!(
            pip.debug_bounds("ui-dialog").is_none(),
            "not in the floating one"
        );
    }
}
