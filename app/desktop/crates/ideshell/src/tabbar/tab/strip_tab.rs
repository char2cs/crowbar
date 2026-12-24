use gpui::{
    App, ClickEvent, CursorStyle, Div, ElementId, InteractiveElement, IntoElement, MouseButton,
    MouseDownEvent, ParentElement, RenderOnce, SharedString, Stateful, StatefulInteractiveElement,
    Styled, Window, div,
};
use protocol::PaneId;
use std::rc::Rc;

use ui::{ClickTarget as _, ContextMenu, Placement, Surface, Theme, Tooltip, TooltipSide};

use crate::tabbar::action::tab_action::TabAction;
use crate::tabbar::action::tab_actions::{TabActions, TabMenu};
use crate::tabbar::look::tab_access::TabAccess;
use crate::tabbar::look::tab_look::TabLook;
use crate::tabbar::tab::end::close_button::CloseButton;
use crate::tabbar::tab::end::tab_end::TabEnd;
use crate::tabbar::tab::face::tab_face::TabFace;
use crate::tabbar::tab::marks::Marks;
use crate::tabbar::tab::tab_frame::group_of;
use crate::tabbar::tab::tab_state::TabState;

#[derive(IntoElement)]
pub struct StripTab {
    pub pane: PaneId,
    pub look: TabLook,
    pub state: TabState,
    pub end: TabEnd,
    pub menu: TabMenu,
    pub actions: TabActions,
    pub ringed: bool,
}

impl RenderOnce for StripTab {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        self.element(window, cx, |tab| tab)
    }
}

impl StripTab {
    pub(crate) fn face(&self) -> TabFace {
        let marks = Marks {
            unsaved: self.look.dirty && self.state == TabState::Active,
            ringed: self.ringed,
        };
        TabFace {
            look: self.look.clone(),
            state: self.state,
            end: self.end,
            marks,
        }
    }

    pub(crate) fn element(
        self,
        window: &Window,
        cx: &App,
        carry: impl FnOnce(Stateful<Div>) -> Stateful<Div>,
    ) -> Div {
        let theme = Theme::of(window, cx);
        let palette = &theme.palette(Surface::Window);
        let (hover_fill, hover_ink) = (palette.accent(), palette.foreground());
        let name = self.pane.as_str().to_owned();
        let face = self.face();
        let TabActions {
            select,
            close,
            remove,
            keep,
        } = self.actions;
        let end = CloseButton {
            name: name.clone(),
            state: self.state,
            end: self.end,
            action: close,
        };
        let tab = face
            .frame(&name, end, &theme)
            .cursor(CursorStyle::PointingHand)
            .hover(move |tab| tab.bg(hover_fill).text_color(hover_ink))
            .on_mouse_down(MouseButton::Left, |_, _, cx| cx.stop_propagation())
            .on_click(choose(select, keep))
            .on_mouse_down(MouseButton::Middle, press(remove))
            .click_target();
        let tip = tooltip_text(&face.look);
        div()
            .flex_none()
            .child(with_menu(&name, (tip, carry(tab)), self.menu))
    }
}

fn press(action: TabAction) -> impl Fn(&MouseDownEvent, &mut Window, &mut App) {
    move |_, window, cx| {
        cx.stop_propagation();
        action(window, cx);
    }
}

fn choose(
    action: TabAction,
    keep: Option<TabAction>,
) -> impl Fn(&ClickEvent, &mut Window, &mut App) {
    let keep: TabAction = keep.unwrap_or_else(|| Rc::new(|_, _| {}));
    move |event, window, cx| {
        action(window, cx);
        let _kept = (event.click_count() >= 2).then(|| keep(window, cx));
    }
}

fn tip_id(name: &str) -> ElementId {
    ElementId::from(SharedString::from(format!("strip-tip-{name}")))
}

fn tooltip_text(look: &TabLook) -> SharedString {
    let locked = match &look.access {
        TabAccess::ReadOnly(reason) => Some(reason.as_ref()),
        TabAccess::Writable => None,
    };
    let lines: Vec<&str> = [Some(look.label.as_ref()), look.path.as_deref(), locked]
        .into_iter()
        .flatten()
        .collect();
    lines.join("\n").into()
}

fn with_menu(
    name: &str,
    (tip, tab): (SharedString, impl IntoElement),
    menu: TabMenu,
) -> ContextMenu {
    let tipped = Tooltip::new(tip_id(name), tip, tab).side(TooltipSide::Bottom);
    ContextMenu::lazy(group_of(name), tipped, move |cx| menu(cx)).placement(Placement::BelowCentre)
}

ui::opaque_debug!(StripTab);

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{
        Context, IntoElement, Modifiers, MouseButton, Render, TestAppContext, Window, div, point,
        px,
    };
    use ui::{Motion, Theme};

    use super::*;
    use crate::tabbar::tab::tab_frame::HEIGHT;

    fn tab_with(actions: TabActions) -> StripTab {
        StripTab {
            pane: PaneId::new("a").expect("valid"),
            look: TabLook::plain("File"),
            state: TabState::Idle,
            end: TabEnd::Close,
            menu: Rc::new(|_| Rc::from(Vec::new())),
            actions,
            ringed: false,
        }
    }

    fn counting(selects: Rc<Cell<u32>>) -> TabActions {
        let select: TabAction = Rc::new(move |_, _| selects.set(selects.get() + 1));
        let nothing: TabAction = Rc::new(|_, _| {});
        TabActions {
            select,
            close: Rc::clone(&nothing),
            remove: nothing,
            keep: None,
        }
    }

    struct Host {
        selects: Rc<Cell<u32>>,
    }

    impl Render for Host {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let actions = counting(Rc::clone(&self.selects));
            div().size_full().child(tab_with(actions))
        }
    }

    #[gpui::test]
    fn a_strip_tab_is_selected_on_release_not_on_press(cx: &mut TestAppContext) {
        cx.update(|cx| {
            Theme::default().install(cx);
            cx.set_global(Motion::default());
        });
        let selects = Rc::new(Cell::new(0));
        let host = Rc::clone(&selects);
        let (_, cx) = cx.add_window_view(move |_, _| Host { selects: host });
        let at = point(px(20.0), px(HEIGHT / 2.0));
        cx.simulate_mouse_down(at, MouseButton::Left, Modifiers::none());
        let pressed = selects.get();
        cx.simulate_mouse_up(at, MouseButton::Left, Modifiers::none());
        assert_eq!(
            (pressed, selects.get()),
            (0, 1),
            "selected once, on release"
        );
    }

    struct Kept {
        keeps: Rc<Cell<u32>>,
    }

    impl Render for Kept {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let keeps = Rc::clone(&self.keeps);
            let keep: TabAction = Rc::new(move |_, _| keeps.set(keeps.get() + 1));
            let actions = TabActions {
                keep: Some(keep),
                ..counting(Rc::new(Cell::new(0)))
            };
            div().size_full().child(tab_with(actions))
        }
    }

    fn click(
        cx: &mut gpui::VisualTestContext,
        click_count: usize,
    ) {
        let position = point(px(20.0), px(HEIGHT / 2.0));
        let down = MouseDownEvent {
            button: MouseButton::Left,
            position,
            modifiers: Modifiers::none(),
            click_count,
            first_mouse: false,
        };
        let up = gpui::MouseUpEvent {
            button: MouseButton::Left,
            position,
            modifiers: Modifiers::none(),
            click_count,
        };
        cx.simulate_event(down);
        cx.simulate_event(up);
    }

    #[gpui::test]
    fn a_double_click_keeps_a_preview_tab_and_a_single_one_does_not(cx: &mut TestAppContext) {
        cx.update(|cx| {
            Theme::default().install(cx);
            cx.set_global(Motion::default());
        });
        let keeps = Rc::new(Cell::new(0));
        let host = Rc::clone(&keeps);
        let (_, cx) = cx.add_window_view(move |_, _| Kept { keeps: host });
        click(cx, 1);
        click(cx, 2);
        assert_eq!(keeps.get(), 1, "kept once, on the second click");
    }

    struct Shown {
        look: TabLook,
        state: TabState,
    }

    impl Render for Shown {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let tab = StripTab {
                look: self.look.clone(),
                state: self.state,
                ..tab_with(counting(Rc::new(Cell::new(0))))
            };
            div().size_full().child(tab)
        }
    }

    fn dot_shown(
        cx: &mut TestAppContext,
        shown: (TabLook, TabState),
    ) -> bool {
        shown_has(cx, shown, "strip-tab-dot")
    }

    fn shown_has(
        cx: &mut TestAppContext,
        (look, state): (TabLook, TabState),
        selector: &'static str,
    ) -> bool {
        cx.update(|cx| {
            Theme::default().install(cx);
            cx.set_global(Motion::default());
        });
        let (_, cx) = cx.add_window_view(move |_, _| Shown { look, state });
        cx.run_until_parked();
        cx.debug_bounds(selector).is_some()
    }

    fn lock_shown(
        cx: &mut TestAppContext,
        look: TabLook,
    ) -> bool {
        shown_has(cx, (look, TabState::Active), "strip-tab-lock")
    }

    #[gpui::test]
    fn only_an_unshown_tab_with_unsaved_work_carries_the_dot(cx: &mut TestAppContext) {
        let unsaved = TabLook::plain("File").unsaved();
        let saved = TabLook::plain("File");
        assert!(
            dot_shown(cx, (unsaved.clone(), TabState::Idle)),
            "unsaved and hidden"
        );
        assert!(
            !dot_shown(cx, (unsaved, TabState::Active)),
            "the shown one has the border"
        );
        assert!(!dot_shown(cx, (saved, TabState::Idle)), "nothing to save");
    }

    #[test]
    fn the_tooltip_names_the_tab_then_its_file_then_its_lock() {
        let file = TabLook::plain("main.rs").at_path("src/main.rs");
        let cases = [
            ("a file", file.clone(), "main.rs\nsrc/main.rs"),
            ("no file", TabLook::plain("Terminal"), "Terminal"),
            (
                "a locked file",
                file.read_only("Read-only: this branch is locked"),
                "main.rs\nsrc/main.rs\nRead-only: this branch is locked",
            ),
        ];
        for (name, look, expected) in cases {
            assert_eq!(tooltip_text(&look).as_ref(), expected, "{name}");
        }
    }

    #[gpui::test]
    fn only_a_read_only_tab_carries_the_lock(cx: &mut TestAppContext) {
        let locked = TabLook::plain("File").read_only("locked");
        assert!(lock_shown(cx, locked), "locked branch");
        assert!(!lock_shown(cx, TabLook::plain("File")), "writable");
    }
}
