use gpui::{
    AppContext as _, Context, Decorations, Entity, FocusHandle, InteractiveElement, IntoElement,
    KeyDownEvent, MouseButton, MouseDownEvent, MouseUpEvent, ParentElement, Render, Styled,
    Subscription, WeakEntity, Window, div,
};
use layout::TabId;
use sidebarview::Sidebar;
use ui::Theme;

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::compose::assembly::space::measured::Measured;
use crate::shell::shell_view::pips::chrome::{pip_corner, pip_frame};
use crate::shell::shell_view::pips::window::pip_layers::PipLayers;
use crate::shell::shell_view::pips::window::pip_parts::PipParts;
use crate::shell::window::frame::backdrop::Backdrop;
use crate::shell::window::frame::traffic_lights;

pub(crate) struct PipWindow {
    shell: WeakEntity<ShellView>,
    tab: TabId,
    layers: Option<Entity<PipLayers>>,
    backdrop: Entity<Backdrop>,
    sidebar: Entity<Sidebar>,
    layout: Entity<layoutview::LayoutView>,
    pub(crate) cover: Entity<ui::Cover>,
    focus: FocusHandle,
    _subscriptions: Vec<Subscription>,
}

type Activation = fn(&mut ShellView, TabId, &mut Window, &mut Context<'_, ShellView>);

impl PipWindow {
    pub(crate) fn new(
        parts: &PipParts,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let cover = ui::Cover::of(window, cx);
        let focus = parts.focus.clone();
        window.focus(&focus, cx);
        let subscriptions = Self::listen((parts, &cover), window, cx);
        Self::close_by_docking(parts, window, cx);
        crate::shell::window::frame::window_vibrancy::follow(window, cx);
        Self {
            shell: parts.shell.clone(),
            tab: parts.tab,
            layers: None,
            backdrop: parts.backdrop.clone(),
            sidebar: parts.sidebar.clone(),
            layout: parts.layout.clone(),
            cover,
            focus,
            _subscriptions: subscriptions,
        }
    }

    fn listen(
        (parts, cover): (&PipParts, &Entity<ui::Cover>),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Vec<Subscription> {
        let tab = parts.tab;
        vec![
            cx.subscribe_in(
                &parts.stage,
                window,
                move |this, _, measured, window, cx| {
                    this.measured((tab, *measured), window, cx);
                },
            ),
            cx.subscribe_in(&parts.layout, window, |this, _, event, window, cx| {
                this.laid_out(event, window, cx);
            }),
            cx.subscribe_in(&parts.sidebar, window, |this, _, event, window, cx| {
                this.tell(window, cx, |shell, _, cx| shell.on_pip_sidebar(event, cx));
            }),
            cx.observe_in(&parts.sidebar, window, |this, _, window, cx| {
                this.tell(window, cx, ShellView::pip_sidebar_changed);
            }),
            cx.observe_window_bounds(window, |this, window, cx| {
                this.tell(window, cx, ShellView::pip_resized);
            }),
            cx.subscribe_in(&parts.frozen, window, |this, _, shot, window, cx| {
                this.tell(window, cx, |shell, _, cx| shell.on_page_painted(shot, cx));
            }),
            cx.observe_in(cover, window, |this, _, window, cx| {
                this.tell(window, cx, |shell, _, cx| shell.pip_covered(cx));
            }),
            cx.observe_window_activation(window, move |this, window, cx| {
                this.activated((tab, ShellView::on_pip_gpui_activation), window, cx);
            }),
            cx.observe_global_in::<ui::WindowActivity>(window, move |this, window, cx| {
                this.activated((tab, ShellView::on_pip_reported_activation), window, cx);
            }),
            cx.on_focus_lost(window, |this, window, cx| {
                window.focus(&this.focus, cx);
                this.tell(window, cx, ShellView::hand_keyboard_to_heir);
            }),
        ]
    }

    fn measured(
        &self,
        (tab, measured): (TabId, Measured),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.tell(window, cx, |shell, window, cx| {
            shell.on_pip_measured((tab, measured), window, cx);
        });
    }

    fn laid_out(
        &self,
        event: &layoutview::LayoutEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.tell(window, cx, |shell, window, cx| {
            shell.on_layout(event, window, cx);
        });
    }

    pub(crate) fn mount_layers(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> Entity<ui::Cover> {
        let layers = PipLayers::new(self.shell.clone(), self.tab);
        self.layers = Some(cx.new(|_| layers));
        self.cover.clone()
    }

    fn close_by_docking(
        parts: &PipParts,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let (shell, tab) = (parts.shell.clone(), parts.tab);
        window.on_window_should_close(cx, move |_, cx| {
            let docked = shell.update(cx, |shell, cx| shell.dock_pip(tab, cx));
            docked.unwrap_or_default();
            true
        });
    }

    fn activated(
        &self,
        (tab, route): (TabId, Activation),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.tell(window, cx, move |shell, window, cx| {
            route(shell, tab, window, cx);
        });
    }

    fn tell(
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
        told: impl FnOnce(&mut ShellView, &mut Window, &mut Context<'_, ShellView>),
    ) {
        let heard = self.shell.update(cx, |shell, cx| told(shell, window, cx));
        heard.unwrap_or_default();
    }

    fn on_key_down(
        &mut self,
        event: &KeyDownEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.tell(window, cx, |shell, window, cx| {
            shell.on_key_down(event, window, cx);
        });
    }

    fn on_pressed(
        &mut self,
        event: &MouseDownEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.tell(window, cx, |shell, window, cx| {
            shell.on_shell_pressed(event, window, cx);
        });
    }

    fn on_released(
        &mut self,
        event: &MouseUpEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.tell(window, cx, |shell, window, cx| {
            shell.on_shell_released(event, window, cx);
        });
    }
}

impl Render for PipWindow {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        window.set_rem_size(Theme::of(window, cx).rem_size());
        let peek = self.sidebar.read(cx).header_shift(window, cx);
        let (corner, paged) = self.layout.read(cx).title_corner();
        let at = pip_corner::lights_shift(corner, peek);
        traffic_lights::follow(window, cx, at);
        let drawn = matches!(window.window_decorations(), Decorations::Client { .. });
        let button =
            (drawn && !paged).then(|| pip_corner::close_button((self.tab, at), self.shell.clone()));
        let content = div()
            .size_full()
            .text_color(Theme::of(window, cx).ink())
            .track_focus(&self.focus)
            .on_key_down(cx.listener(Self::on_key_down))
            .capture_any_mouse_down(cx.listener(Self::on_pressed))
            .on_mouse_up(MouseButton::Left, cx.listener(Self::on_released))
            .on_mouse_up(MouseButton::Right, cx.listener(Self::on_released))
            .relative()
            .flex()
            .flex_col()
            .debug_selector(|| "pip-window".into())
            .child(self.backdrop.clone())
            .child(ui::hear())
            .child(
                div()
                    .relative()
                    .flex_1()
                    .min_h_0()
                    .child(self.sidebar.clone()),
            )
            .children(button)
            .children(self.layers.clone());
        pip_frame::framed(content, window, cx)
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::shell::shell_state::bridge::host::event::outcome::Outcome;
    use crate::shell::shell_view::pips::test_support::{
        MAIN, float, floating_count, listed, moved_to, tab_of, tabs, with_two_tabs,
    };

    #[gpui::test]
    fn a_floating_window_takes_the_ui_font_size_as_it_changes(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        pip.update(|_, cx| ui::Theme::default().with_ui_font_size(24.0).install(cx));
        pip.update(|window, _| window.refresh());
        pip.run_until_parked();
        let rem = pip.update(|window, _| f32::from(window.rem_size()));
        assert!((rem - 25.6).abs() < 1e-3, "{rem}");
    }

    #[gpui::test]
    fn closing_a_floating_window_brings_its_tab_home(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        let home = moved_to(&opened, MAIN);
        assert!(pip.simulate_close(), "the close button closes it");
        opened.window.run_until_parked();
        assert_eq!(floating_count(&opened), 0, "docked");
        assert_eq!(listed(&mut opened), 2, "back in the strip");
        assert_eq!(moved_to(&opened, MAIN), home + 1, "the page came home");
    }

    #[gpui::test]
    fn a_floating_window_gives_its_tab_the_whole_window_up_to_its_top_edge(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let mut pip = float(&mut opened, tab);
        let stage = pip.debug_bounds("workspace-stage").expect("a stage");
        let window = pip.update(|window, _| window.viewport_size());
        assert_eq!(stage.top(), gpui::px(0.0), "no title bar above the tab");
        assert!(
            pip.debug_bounds("window-grip").is_none(),
            "no separate grip"
        );
        assert_eq!(stage.bottom(), window.height, "{stage:?} in {window:?}");
        assert!(
            stage.size.width * 2.0 > window.width,
            "{stage:?} in {window:?}"
        );
    }

    #[gpui::test]
    fn a_page_asking_its_window_to_close_brings_its_tab_home(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        let _pip = float(&mut opened, tab);
        let held = tab_of(&opened, tab).map_or_else(Vec::new, |tab| tab.pane_ids());
        let pane = held.first().cloned().expect("a page in the floating tab");
        let outcome = Outcome {
            closes: vec![pane],
            ..Outcome::default()
        };
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.apply_outcome(outcome, cx);
        });
        opened.window.run_until_parked();
        assert_eq!(floating_count(&opened), 0, "docked");
        assert_eq!(listed(&mut opened), 2, "back in the strip");
    }
}
