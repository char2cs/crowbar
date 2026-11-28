use gpui::prelude::FluentBuilder;
use gpui::{
    App, Bounds, CursorStyle, ElementId, Entity, Hsla, InteractiveElement, IntoElement,
    ParentElement, Pixels, RenderOnce, Styled, Window, canvas, div, px,
};
use ui::{Palette, Surface, Theme, radius, shadow};

use crate::strip_metrics::BODY_HEIGHT;
use crate::tab::joined_outline::{CachedOutline, outline_in};
use crate::tab::member_strip::{member_strip, surface_of};
use crate::tab::member_view::MemberView;
use crate::tab::shell_look::ShellLook;
use crate::tab::tab_form::TabForm;
use crate::tab::{CloseAction, close_of};

const PADDING_LEFT: f32 = 10.0;
const PADDING_RIGHT: f32 = 28.0;
const GAP: f32 = 6.0;
const LIFTED_SHADOW: f32 = 0.15;

#[derive(IntoElement)]
pub(crate) struct TabShell {
    pub(crate) id: ElementId,
    pub(crate) members: Vec<MemberView>,
    pub(crate) look: ShellLook,
    pub(crate) width: f32,
    pub(crate) hover: f32,
    pub(crate) on_close: Option<CloseAction>,
}

impl RenderOnce for TabShell {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let theme = Theme::of(cx);
        let (surface, family) = (surface_of(self.look), theme.ui_family());
        let (chrome, own) = (theme.palette(Surface::Chrome), theme.palette(surface));
        let look = self.look;
        let (fill, ink) = paint_of(look, self.hover, (&theme.palette(Surface::Window), &chrome));
        let joined = joins(look, self.members.len());
        let outline = joined.then(|| {
            let cache = window.use_keyed_state((self.id.clone(), "outline"), cx, |_, _| None);
            outline(cache, fill)
        });
        let edge = edge_of(look, &chrome).map(edge);
        let close = close_of(
            &self.id,
            (look, (ink, own.sidebar_element_hover())),
            self.on_close,
        );
        let members = member_strip(self.id.clone(), self.members, (look, ink));
        body(self.id, self.width, look)
            .when(!joined, |body| body.bg(fill))
            .font_family(family)
            .children(outline)
            .children(edge)
            .children(members)
            .children(close)
    }
}

fn joins(
    look: ShellLook,
    members: usize,
) -> bool {
    look == ShellLook::Active && TabForm::of(members) == TabForm::Joined
}

fn paint_of(
    look: ShellLook,
    hover: f32,
    (window, chrome): (&Palette, &Palette),
) -> (Hsla, Hsla) {
    match look {
        ShellLook::Idle => (
            chrome.sidebar_tab_hover().opacity(hover),
            chrome.foreground(),
        ),
        ShellLook::Active => (window.pane_chrome_bg(), window.foreground()),
        ShellLook::Lifted => (chrome.control_surface(), chrome.control_foreground()),
        ShellLook::MergeTarget => (chrome.sidebar_drop_nest(), chrome.foreground()),
    }
}

fn edge_of(
    look: ShellLook,
    chrome: &Palette,
) -> Option<Hsla> {
    match look {
        ShellLook::Lifted => Some(chrome.border()),
        ShellLook::MergeTarget => Some(chrome.sidebar_drop_nest_edge()),
        ShellLook::Idle | ShellLook::Active => None,
    }
}

fn body(
    id: ElementId,
    width: f32,
    look: ShellLook,
) -> gpui::Stateful<gpui::Div> {
    let body = div()
        .id(id)
        .debug_selector(|| "tab-body".into())
        .relative()
        .flex()
        .flex_none()
        .items_center()
        .gap(px(GAP))
        .w(px(width))
        .h(px(BODY_HEIGHT))
        .pl(px(PADDING_LEFT))
        .pr(px(PADDING_RIGHT))
        .rounded(radius::LG);
    match look {
        ShellLook::Lifted => body.shadow(shadow::md(LIFTED_SHADOW)),
        ShellLook::Idle | ShellLook::Active | ShellLook::MergeTarget => {
            body.cursor(CursorStyle::PointingHand)
        },
    }
}

fn outline(
    cache: Entity<CachedOutline>,
    fill: Hsla,
) -> impl IntoElement {
    let build = move |body: Bounds<Pixels>, _: &mut Window, cx: &mut App| {
        cache.update(cx, |cache, _| outline_in(cache, body))
    };
    let paint = move |_, path: Option<gpui::Path>, window: &mut Window, _: &mut App| {
        fill_path((path, fill), window);
    };
    canvas(build, paint).absolute().inset_0()
}

fn fill_path(
    (path, fill): (Option<gpui::Path>, Hsla),
    window: &mut Window,
) {
    if let Some(path) = path {
        window.paint_path(path, fill);
    }
}

fn edge(color: Hsla) -> gpui::Div {
    div()
        .absolute()
        .inset_0()
        .rounded(radius::LG)
        .border_1()
        .border_color(color)
}

#[cfg(test)]
mod tests {
    use gpui::{Context, Render, TestAppContext};
    use protocol::PaneId;
    use ui::Motion;

    use super::*;
    use crate::tab::member_focus::MemberFocus;
    use crate::tab::member_kind::MemberKind;

    struct Probe {
        labels: &'static [&'static str],
        look: ShellLook,
    }

    impl Render for Probe {
        fn render(
            &mut self,
            _window: &mut Window,
            _cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            let members = self
                .labels
                .iter()
                .enumerate()
                .map(|(index, label)| MemberView {
                    pane: PaneId::new(format!("pane{index}")).expect("id"),
                    label: (*label).into(),
                    provisional: false,
                    working: false,
                    kind: MemberKind::Chat,
                    glyph: None,
                    focus: MemberFocus::Focused,
                });
            div().flex().child(TabShell {
                id: ElementId::from("probe"),
                members: members.collect(),
                look: self.look,
                width: 234.0,
                hover: 0.0,
                on_close: Some(idle_close()),
            })
        }
    }

    fn idle_close() -> CloseAction {
        std::rc::Rc::new(|_, _| {})
    }

    fn drawn(
        cx: &mut TestAppContext,
        probe: Probe,
        part: &'static str,
    ) -> Bounds<Pixels> {
        cx.update(|cx| {
            ui::init(cx).expect("ui init");
            cx.set_global(Theme::default());
            cx.set_global(Motion::default());
        });
        let (_, cx) = cx.add_window_view(|_, _| probe);
        cx.run_until_parked();
        cx.debug_bounds(part).unwrap_or_default()
    }

    const ONE: &[&str] = &["New chat"];
    const SET: &[&str] = &["New chat", "Terminal", "Review"];

    fn probe(
        labels: &'static [&'static str],
        look: ShellLook,
    ) -> Probe {
        Probe { labels, look }
    }

    #[gpui::test]
    fn the_body_is_30px_with_an_18px_close_6px_from_its_top_and_right(cx: &mut TestAppContext) {
        let body = drawn(cx, probe(ONE, ShellLook::Active), "tab-body");
        let close = drawn(cx, probe(ONE, ShellLook::Active), "tab-close");
        assert_eq!(body.size, gpui::size(px(234.0), px(30.0)), "body");
        assert_eq!(close.size, gpui::size(px(18.0), px(18.0)), "close");
        assert_eq!(close.top() - body.top(), px(6.0), "from the top");
        assert_eq!(body.right() - close.right(), px(6.0), "from the right");
    }

    #[gpui::test]
    fn becoming_active_leaves_the_label_in_place(cx: &mut TestAppContext) {
        let idle = drawn(cx, probe(ONE, ShellLook::Idle), "tab-label");
        let active = drawn(cx, probe(ONE, ShellLook::Active), "tab-label");
        assert_eq!(active, idle);
    }

    #[gpui::test]
    fn the_members_of_a_set_leave_their_labels_room_instead_of_a_resting_glyph(
        cx: &mut TestAppContext
    ) {
        let set = drawn(cx, probe(SET, ShellLook::Idle), "tab-label");
        let lone = drawn(cx, probe(ONE, ShellLook::Idle), "tab-label");
        assert!(set.size.width >= px(50.0), "a label of three: {set:?}");
        assert!(lone.size.width >= px(150.0), "a lone tab keeps its room");
    }

    #[test]
    fn only_the_active_tab_of_one_pane_joins_it() {
        let cases = [
            (ShellLook::Active, 1, true),
            (ShellLook::Active, 2, false),
            (ShellLook::Idle, 1, false),
            (ShellLook::Lifted, 1, false),
        ];
        for (look, members, expected) in cases {
            assert_eq!(joins(look, members), expected, "{look:?} of {members}");
        }
    }

    #[test]
    fn an_active_tab_wears_the_pane_and_a_resting_one_the_chrome_ink_under_a_fading_hover() {
        let theme = Theme::default();
        let (window, chrome) = (
            theme.palette(Surface::Window),
            theme.palette(Surface::Chrome),
        );
        let hover = chrome.sidebar_tab_hover();
        let cases = [
            (
                ShellLook::Active,
                0.0,
                (window.pane_chrome_bg(), window.foreground()),
            ),
            (
                ShellLook::Idle,
                0.0,
                (hover.opacity(0.0), chrome.foreground()),
            ),
            (ShellLook::Idle, 1.0, (hover, chrome.foreground())),
        ];
        for (look, lit, expected) in cases {
            let seen = paint_of(look, lit, (&window, &chrome));
            assert_eq!(seen, expected, "{look:?} at {lit}");
        }
    }
}
