use crate::shell::shell_view::ShellView;
use gpui::App;
use gpui::Context;
use gpui::Div;
use gpui::Entity;
use gpui::IntoElement;
use gpui::ParentElement;
use gpui::Render;
use gpui::Styled;
use gpui::div;
use ui::Portal;
use ui::layer;

impl ShellView {
    pub(in crate::shell::shell_view) fn modal_open(
        &self,
        cx: &App,
    ) -> bool {
        self.new_thread.is_some() || self.pane_modal.is_some() || self.other_modal_open(cx)
    }

    pub(in crate::shell::shell_view) fn floating(
        &self,
        cx: &mut Context<'_, Self>,
    ) -> Option<Portal> {
        let modal = self.modal_open(cx);
        let shown = modal || self.readout.view.is_some() || self.floats_toasts(cx);
        if !shown {
            return None;
        }
        let shell = cx.entity();
        let portal = Portal::cover("shell-layers", move |_, cx| shell.read(cx).layers(cx));
        let portal = portal.priority(layer::MODAL);
        if !modal {
            return Some(portal);
        }
        Some(portal.float(ui::Float::Modal))
    }

    pub(in crate::shell::shell_view) fn layers(
        &self,
        cx: &App,
    ) -> Div {
        let gate = Some(&self.startup).filter(|gate| gate.read(cx).covers());
        div()
            .relative()
            .size_full()
            .children(gate.is_none().then(|| self.dialog_layers()))
            .children(layer(gate))
            .children(self.readout.view.clone().map(solid))
            .children(layer(self.backend.crash.as_ref().map(|(panel, _)| panel)))
            .children(self.floats_toasts(cx).then(|| self.notices.clone()))
    }
}

pub(in crate::shell::shell_view) fn solid(content: impl IntoElement) -> ui::Shaped {
    ui::Shaped::solid(content, gpui::px(0.0))
}

pub(in crate::shell::shell_view) fn layer<V: Render>(view: Option<&Entity<V>>) -> Option<Div> {
    view.map(|view| div().absolute().inset_0().child(view.clone()))
}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, TestAppContext, Window};

    use super::*;

    struct Probe;

    impl Render for Probe {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div()
        }
    }

    #[gpui::test]
    fn an_open_overlay_gets_a_full_window_layer_and_a_closed_one_none(cx: &mut TestAppContext) {
        let open = cx.new(|_| Probe);
        assert!(layer(Some(&open)).is_some(), "open");
        assert!(layer::<Probe>(None).is_none(), "closed");
    }

    #[gpui::test]
    fn a_layer_is_pinned_to_every_window_edge_because_a_percent_size_collapses_in_the_live_window(
        cx: &mut TestAppContext
    ) {
        let open = cx.new(|_| Probe);
        let mut shown = layer(Some(&open)).expect("an open overlay has a layer");
        let inset = &shown.style().inset;
        let pinned = [inset.top, inset.left, inset.right, inset.bottom]
            .iter()
            .all(|edge| *edge == Some(gpui::px(0.0).into()));
        assert!(pinned, "{inset:?}");
    }
}
