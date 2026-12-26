use std::rc::Rc;

use gpui::{
    App, Div, FontWeight, InteractiveElement, IntoElement, MouseButton, ParentElement, Pixels,
    RenderOnce, SharedString, StatefulInteractiveElement, Styled, Window, div, px,
    transparent_black,
};
use keymap::{Keymap, ShellCommand};
use protocol::PaneId;
use ui::{ClickTarget as _, HoverFill, Icon, Surface, Theme, radius, spacing, text_size};

use crate::panes::surface::content::source::ide_menu::ide_menu_action::IdeMenuAction;
use crate::shell::inbox::request::shell_request::ShellRequest;

const WIDTH: Pixels = px(360.0);
const TIGHT_MARGIN: Pixels = px(2.0);
const ROW_TEXT: gpui::Rems = text_size::of(13.0);
const HINT_TEXT: gpui::Rems = text_size::of(11.0);

type Group = (&'static str, &'static [IdeMenuAction]);

const GROUPS: [Group; 3] = [
    ("Open", &[IdeMenuAction::OpenFile, IdeMenuAction::NewFile]),
    ("Run", &[IdeMenuAction::Terminal, IdeMenuAction::Browser]),
    ("Pick up again", &[IdeMenuAction::ReopenClosed]),
];

#[derive(IntoElement)]
pub(crate) struct IdeMenuView {
    pub(super) chat: PaneId,
    pub(super) keymap: Rc<Keymap>,
    pub(super) requests: async_channel::Sender<ShellRequest>,
}

impl RenderOnce for IdeMenuView {
    fn render(
        self,
        window: &mut Window,
        cx: &mut App,
    ) -> impl IntoElement {
        let groups = GROUPS.map(|group| self.group(group, (&mut *window, &mut *cx)));
        let column = div()
            .flex()
            .flex_col()
            .flex_none()
            .w_full()
            .max_w(WIDTH)
            .mt(spacing::STEP_4)
            .font_family(Theme::of(window, cx).ui_family())
            .text_size(ROW_TEXT)
            .children(groups);
        div()
            .id(SharedString::from(format!("ide-menu-{}", self.chat)))
            .size_full()
            .flex()
            .flex_col()
            .items_center()
            .overflow_y_scroll()
            .child(column)
    }
}

impl IdeMenuView {
    fn group(
        &self,
        (heading, actions): Group,
        (window, cx): (&mut Window, &mut App),
    ) -> Div {
        let rows: Vec<_> = actions
            .iter()
            .map(|action| {
                self.row(*action, (&mut *window, &mut *cx))
                    .into_any_element()
            })
            .collect();
        div()
            .flex()
            .flex_col()
            .child(heading_of(heading, window, cx))
            .children(rows)
    }

    fn row(
        &self,
        action: IdeMenuAction,
        (window, cx): (&mut Window, &mut App),
    ) -> impl IntoElement + use<> {
        let theme = Theme::of(window, cx);
        let palette = theme.palette(Surface::Window);
        let label = action.label();
        let name = format!("ide-menu-{label}");
        let hint = hint_of(&self.keymap, action.command()).map(|chord| {
            div()
                .debug_selector(move || format!("ide-menu-hint-{label}"))
                .font_family(theme.mono_family())
                .text_size(HINT_TEXT)
                .text_color(palette.muted_foreground())
                .child(chord)
        });
        let id = SharedString::from(format!("{name}-{}", self.chat));
        let base = row_frame()
            .debug_selector(move || name)
            .child(Icon::new(action.icon()))
            .child(div().flex_1().min_w_0().truncate().child(label))
            .children(hint);
        let (requests, chat) = (self.requests.clone(), self.chat.clone());
        HoverFill::new(id, palette.sidebar_element_hover())
            .apply(base, (window, cx))
            .on_mouse_down(MouseButton::Left, |_, window, _| window.prevent_default())
            .click_target()
            .on_click(move |_, _, _| choose(&requests, &chat, action))
    }
}

fn heading_of(
    text: &'static str,
    window: &Window,
    cx: &App,
) -> Div {
    let ink = Theme::of(window, cx)
        .palette(Surface::Window)
        .muted_foreground();
    div()
        .mt(spacing::STEP_3_5)
        .mx(spacing::STEP_3)
        .mb(TIGHT_MARGIN)
        .text_size(text_size::XS)
        .font_weight(FontWeight::MEDIUM)
        .text_color(ink)
        .child(text)
}

fn row_frame() -> Div {
    div()
        .flex()
        .flex_none()
        .items_center()
        .gap(spacing::STEP_1_5)
        .h(spacing::STEP_9)
        .my(TIGHT_MARGIN)
        .mx(spacing::STEP_1_5)
        .px(spacing::STEP_1_5)
        .border_1()
        .border_color(transparent_black())
        .rounded(radius::LG)
        .font_weight(FontWeight::MEDIUM)
        .cursor_pointer()
}

fn hint_of(
    keymap: &Keymap,
    command: ShellCommand,
) -> Option<String> {
    let chord = chord::Chord::parse(keymap.chord_of(command)?)?;
    Some(chord.label(chord::Primary::native()))
}

fn choose(
    requests: &async_channel::Sender<ShellRequest>,
    chat: &PaneId,
    action: IdeMenuAction,
) {
    let chat = chat.clone();
    let request = ShellRequest::IdeMenuChoice { chat, action };
    if requests.try_send(request).is_err() {
        tracing::debug!("the shell is closing; an IDE menu choice goes unseen");
    }
}

ui::opaque_debug!(IdeMenuView);

#[cfg(test)]
mod tests {
    use gpui::{Context, Modifiers, Render, TestAppContext};

    use super::*;

    struct Menu {
        requests: async_channel::Sender<ShellRequest>,
    }

    impl Render for Menu {
        fn render(
            &mut self,
            _: &mut Window,
            _: &mut Context<'_, Self>,
        ) -> impl IntoElement {
            IdeMenuView {
                chat: PaneId::new("c1").unwrap(),
                keymap: Rc::new(Keymap::defaults()),
                requests: self.requests.clone(),
            }
        }
    }

    #[test]
    fn a_bound_command_hints_its_chord_and_an_unbound_one_draws_none() {
        const CASES: [(ShellCommand, Option<&str>); 2] = [
            (ShellCommand::NewTerminal, Some("mod+j")),
            (ShellCommand::NewBrowser, Some("mod+shift+b")),
        ];
        for (command, chord) in CASES {
            let expected = chord
                .and_then(chord::Chord::parse)
                .map(|chord| chord.label(chord::Primary::native()));
            assert_eq!(
                hint_of(&Keymap::defaults(), command),
                expected,
                "{command:?}"
            );
        }
    }

    #[gpui::test]
    fn a_clicked_row_asks_the_shell_for_its_action_in_that_chat(cx: &mut TestAppContext) {
        cx.update(|cx| {
            ui::init(cx).expect("ui init");
            Theme::default().install(cx);
        });
        let (requests, asked) = async_channel::unbounded();
        let (_, cx) = cx.add_window_view(move |_, _| Menu { requests });
        cx.run_until_parked();
        let row = cx.debug_bounds("ide-menu-Browser").expect("the row");
        cx.simulate_click(row.center(), Modifiers::none());
        let expected = ShellRequest::IdeMenuChoice {
            chat: PaneId::new("c1").unwrap(),
            action: IdeMenuAction::Browser,
        };
        assert_eq!(asked.try_recv(), Ok(expected));
    }

    fn paints_a_glyph(
        label: &str,
        cx: &mut gpui::VisualTestContext,
    ) -> bool {
        let selector: &'static str = Box::leak(format!("ide-menu-{label}").into_boxed_str());
        let row = cx.debug_bounds(selector).expect("the row");
        cx.update(|window, _| {
            let row = row.scale(window.scale_factor());
            let mut sprites = window.rendered_scene().monochrome_sprites.iter();
            sprites.any(|sprite| row.contains(&sprite.bounds.center()))
        })
    }

    #[gpui::test]
    fn every_row_paints_its_icon(cx: &mut TestAppContext) {
        cx.update(|cx| {
            ui::init(cx).expect("ui init");
            Theme::default().install(cx);
        });
        let (requests, _asked) = async_channel::unbounded();
        let (_, cx) = cx.add_window_view(move |_, _| Menu { requests });
        cx.run_until_parked();
        let rows = GROUPS.iter().flat_map(|(_, actions)| actions.iter());
        let bare: Vec<&str> = rows
            .map(|action| action.label())
            .filter(|label| !paints_a_glyph(label, cx))
            .collect();
        assert_eq!(bare, Vec::<&str>::new(), "rows without a glyph");
    }
}
