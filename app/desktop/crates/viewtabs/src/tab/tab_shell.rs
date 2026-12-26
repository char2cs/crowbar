use gpui::prelude::FluentBuilder;
use gpui::{
    App, Bounds, CursorStyle, ElementId, Entity, Hsla, InteractiveElement, IntoElement,
    ParentElement, Pixels, RenderOnce, Styled, Window, canvas, div, px,
};
use ui::{Palette, Surface, Theme, radius};

use crate::strip::strip_metrics::BODY_HEIGHT;
use crate::tab::member::member_strip::member_strip;
use crate::tab::member::member_view::MemberView;
use crate::tab::paint::joined_outline::{CachedOutline, outline_in};
use crate::tab::paint::shell_look::ShellLook;
use crate::tab::paint::strip_paint::StripPaint;
use crate::tab::tab_form::TabForm;
use crate::tab::{CloseAction, MemberPress, close_of};

const PADDING_LEFT: f32 = 10.0;
const PADDING_RIGHT: f32 = 28.0;
const GAP: f32 = 6.0;

#[derive(IntoElement)]
pub(crate) struct TabShell {
    pub(crate) id: ElementId,
    pub(crate) members: Vec<MemberView>,
    pub(crate) look: ShellLook,
    pub(crate) width: f32,
    pub(crate) hover: f32,
    pub(crate) merged: (f32, f32),
    pub(crate) depth: Option<f32>,
    pub(crate) lift: f32,
    pub(crate) on_close: Option<CloseAction>,
    pub(crate) on_member_press: Option<MemberPress>,
    pub(crate) pinned: bool,
}

impl TabShell {
    pub(crate) fn lifted(
        mut self,
        lift: f32,
    ) -> Self {
        self.lift = lift;
        self
    }
}

impl RenderOnce for TabShell {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let theme = Theme::of(window, cx);
        let (surface, family) = (self.look.surface(), theme.ui_family());
        let (chrome, own) = (theme.palette(Surface::Chrome), theme.palette(surface));
        let look = self.look;
        let (fill, ink) = paint_of(look, self.hover, (&theme.palette(Surface::Window), &chrome));
        let joined = self.depth.filter(|_| joins(look, self.members.len()));
        let outline = joined.map(|depth| {
            let cache = window.use_keyed_state((self.id.clone(), "outline"), cx, |_, _| None);
            outline(cache, (fill, self.merged)).h(px(depth))
        });
        let edge = (look == ShellLook::MergeTarget).then(|| edge(chrome.sidebar_drop_nest_edge()));
        let close_ink = (ink, own.sidebar_element_hover());
        let pin = self.pinned.then(|| own.pane_accent());
        let close = close_of(&self.id, close_ink, (self.on_close, pin));
        let paint = StripPaint {
            look,
            ink,
            on_tint: own.primary_foreground(),
        };
        let members = member_strip(self.id.clone(), self.members, (paint, self.on_member_press));
        let ground = (chrome.sidebar_solid(), self.lift);
        let body = body(self.id, self.width)
            .when(joined.is_none(), |body| body.bg(fill))
            .font_family(family)
            .children(outline)
            .children(edge)
            .children(members)
            .child(close);
        grounded(body, ground)
    }
}

fn grounded(
    body: impl IntoElement,
    (ground, lift): (Hsla, f32),
) -> gpui::Div {
    div()
        .flex()
        .rounded(radius::LG)
        .bg(ground.opacity(lift))
        .child(body)
}

fn joins(
    look: ShellLook,
    members: usize,
) -> bool {
    look == ShellLook::Active && joins_pane(members)
}

pub(crate) fn joins_pane(members: usize) -> bool {
    TabForm::of(members) == TabForm::Joined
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
        ShellLook::MergeTarget => (chrome.sidebar_drop_nest(), chrome.foreground()),
    }
}

fn body(
    id: ElementId,
    width: f32,
) -> gpui::Stateful<gpui::Div> {
    div()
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
        .rounded(radius::LG)
        .cursor(CursorStyle::PointingHand)
}

fn outline(
    cache: Entity<CachedOutline>,
    (fill, merged): (Hsla, (f32, f32)),
) -> gpui::Canvas<Option<gpui::Path>> {
    let build = move |frame: Bounds<Pixels>, _: &mut Window, cx: &mut App| {
        cache.update(cx, |cache, _| outline_in(cache, (frame, merged)))
    };
    let paint = move |_, path: Option<gpui::Path>, window: &mut Window, _: &mut App| {
        fill_path((path, fill), window);
    };
    canvas(build, paint).absolute().top_0().left_0().w_full()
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
    use sidebar::{Activity, Mark};
    use ui::Motion;

    use super::*;
    use crate::tab::member::member_focus::MemberFocus;
    use crate::tab::member::member_kind::MemberKind;

    struct Probe {
        members: Vec<MemberView>,
        look: ShellLook,
    }

    impl Render for Probe {
        fn render(
            &mut self,
            _window: &mut Window,
            _cx: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            div().flex().child(TabShell {
                id: ElementId::from("probe"),
                members: self.members.clone(),
                look: self.look,
                width: 234.0,
                hover: 0.0,
                merged: (0.0, 0.0),
                depth: Some(36.0),
                lift: 0.0,
                on_close: Some(idle_close()),
                on_member_press: None,
                pinned: false,
            })
        }
    }

    fn member((index, label): (usize, &&str)) -> MemberView {
        MemberView {
            pane: PaneId::new(format!("pane{index}")).expect("id"),
            label: (*label).to_owned().into(),
            provisional: false,
            working: false,
            kind: MemberKind::Chat,
            mark: None,
            focus: MemberFocus::Focused,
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
            Theme::default().install(cx);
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
        let members = labels.iter().enumerate().map(member).collect();
        Probe { members, look }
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
    fn every_member_of_a_set_draws_its_logo_beside_its_label(cx: &mut TestAppContext) {
        let logo = |entry| MemberView {
            mark: Some(Mark::Emoji("x".into())),
            ..member(entry)
        };
        let set = Probe {
            members: SET.iter().enumerate().map(logo).collect(),
            look: ShellLook::Idle,
        };
        let icon = drawn(cx, set, "tab-mark");
        let set = drawn(cx, probe(SET, ShellLook::Idle), "tab-label");
        let lone = drawn(cx, probe(ONE, ShellLook::Idle), "tab-label");
        assert_eq!(icon.size, gpui::size(px(16.0), px(16.0)), "an icon");
        assert!(set.size.width >= px(30.0), "a label of three: {set:?}");
        assert!(lone.size.width >= px(150.0), "a lone tab keeps its room");
    }

    #[gpui::test]
    fn a_thread_without_a_logo_gives_its_label_the_icons_room(cx: &mut TestAppContext) {
        let label = drawn(cx, probe(ONE, ShellLook::Idle), "tab-label");
        let body = drawn(cx, probe(ONE, ShellLook::Idle), "tab-body");
        assert_eq!(label.left() - body.left(), px(10.0));
    }

    const ICONS: [&str; 3] = ["tab-spinner", "tab-mark", "tab-glyph"];

    fn lone(
        working: Activity,
        mark: Option<Mark>,
    ) -> MemberView {
        MemberView {
            working: working == Activity::Working,
            mark,
            ..member((0, &"New chat"))
        }
    }

    fn width_of(
        cx: &mut TestAppContext,
        only: &MemberView,
        part: &'static str,
    ) -> f32 {
        let probe = Probe {
            members: vec![only.clone()],
            look: ShellLook::Idle,
        };
        f32::from(drawn(cx, probe, part).size.width)
    }

    #[gpui::test]
    fn a_working_member_shows_the_spinner_in_place_of_its_icon(cx: &mut TestAppContext) {
        let logo = Some(Mark::Letter {
            letter: 'C',
            tint: sidebar::AvatarTint::Rose,
        });
        let cases = [
            (Activity::Working, logo.clone(), [12.0, 0.0, 0.0]),
            (Activity::Working, None, [12.0, 0.0, 0.0]),
            (Activity::Idle, logo, [0.0, 16.0, 0.0]),
            (
                Activity::Idle,
                Some(Mark::Emoji("x".into())),
                [0.0, 16.0, 0.0],
            ),
            (Activity::Idle, Some(Mark::Fallback), [0.0, 0.0, 0.0]),
            (Activity::Idle, None, [0.0, 0.0, 0.0]),
        ];
        for (working, mark, expected) in cases {
            let only = lone(working, mark);
            let seen = ICONS.map(|part| width_of(cx, &only, part));
            assert_eq!(seen, expected, "{only:?}");
        }
    }

    #[gpui::test]
    fn settings_keeps_its_gear(cx: &mut TestAppContext) {
        let only = MemberView {
            kind: MemberKind::Settings,
            ..lone(Activity::Idle, None)
        };
        assert_eq!(width_of(cx, &only, "tab-glyph"), 16.0);
    }

    fn dot_colours(
        cx: &mut TestAppContext,
        look: ShellLook,
    ) -> (Vec<Hsla>, Hsla) {
        cx.update(|cx| {
            ui::init(cx).expect("ui init");
            Theme::default().install(cx);
            cx.set_global(Motion::default());
        });
        let only = lone(Activity::Working, None);
        let members = vec![only];
        let (_, cx) = cx.add_window_view(|_, _| Probe { members, look });
        cx.run_until_parked();
        let area = cx.debug_bounds("tab-spinner").expect("a spinner");
        cx.update(|window, cx| {
            let theme = Theme::of(window, cx);
            let (own, chrome) = (Surface::Window, Surface::Chrome);
            let palettes = (&theme.palette(own), &theme.palette(chrome));
            let (_, ink) = paint_of(look, 0.0, palettes);
            (inks_within(window, area), ink)
        })
    }

    fn inks_within(
        window: &Window,
        area: Bounds<Pixels>,
    ) -> Vec<Hsla> {
        let area = area.scale(window.scale_factor());
        let sprites = window.rendered_scene().monochrome_sprites.iter();
        let within = sprites.filter(|sprite| area.contains(&sprite.bounds.origin));
        within.map(|sprite| sprite.color).collect()
    }

    #[gpui::test]
    fn the_spinner_is_drawn_in_the_ink_of_the_tab_s_text(cx: &mut TestAppContext) {
        for look in [ShellLook::Active, ShellLook::Idle] {
            let (dots, ink) = dot_colours(&mut cx.new_app(), look);
            let hue = |colour: &Hsla| (colour.h, colour.s, colour.l);
            assert!(!dots.is_empty(), "{look:?}: dots are painted");
            let inked = dots.iter().all(|dot| hue(dot) == hue(&ink));
            assert!(inked, "{look:?}: {dots:?} beside {ink:?}");
        }
    }

    #[test]
    fn only_the_active_tab_of_one_pane_joins_it() {
        let cases = [
            (ShellLook::Active, 1, true),
            (ShellLook::Active, 2, false),
            (ShellLook::Idle, 1, false),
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
