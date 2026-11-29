mod host_action;

pub(crate) use host_action::HostAction;

use gpui::{
    App, Div, FontWeight, Hsla, InteractiveElement, ParentElement, SharedString, Stateful, Styled,
    div, px,
};
use sidebar::{Host, HostTone, ScopeSync};
use ui::{Icon, IconName, Surface, Theme};

use crate::column::overview::tail::TailLine;
use crate::panels::row_shell;
use crate::sidebar::{ICON_LARGE, Sidebar, TEXT_BODY, TEXT_SMALL};

const MARGIN_X: f32 = 12.0;
const TOP: f32 = 12.0;
const BOTTOM: f32 = 2.0;

pub(super) fn note(
    text: impl Into<SharedString>,
    ink: Hsla,
) -> Div {
    div()
        .flex_none()
        .mx(px(MARGIN_X))
        .mt(px(TOP))
        .mb(px(BOTTOM))
        .text_size(TEXT_SMALL)
        .text_color(ink)
        .child(text.into())
}

pub(super) fn action_row(
    (selector, icon, label): (&'static str, IconName, &'static str),
    cx: &App,
) -> Stateful<Div> {
    let palette = &Theme::of(cx).palette(Surface::Chrome);
    let hover = palette.sidebar_tab_hover();
    let label = div()
        .text_size(TEXT_BODY)
        .font_weight(FontWeight::MEDIUM)
        .child(label);
    row_shell(selector.into(), 0, palette)
        .debug_selector(move || selector.into())
        .flex_none()
        .cursor_pointer()
        .hover(move |style| style.bg(hover))
        .child(Icon::new(icon).size(ICON_LARGE))
        .child(label)
}

fn note_text(
    host: &Host,
    spaces: usize,
) -> Option<String> {
    let name = &host.name;
    match host.state.tone() {
        HostTone::Offline => Some(format!("{name} is offline.")),
        HostTone::NeedsAttention => Some(format!("{name}: {}.", host.state.label())),
        HostTone::Online if spaces == 0 => Some(format!("No spaces on {name} yet.")),
        HostTone::Online | HostTone::Unsettled => None,
    }
}

impl Sidebar {
    pub(super) fn host_note_lines(
        &self,
        spaces: usize,
    ) -> Vec<TailLine> {
        let shown = self.viewed_host();
        let mut hosts = self.data.hosts().into_iter();
        let Some(host) = hosts.find(|host| Some(&host.id) == shown.as_ref()) else {
            return Vec::new();
        };
        let loading = self.data.sync() != ScopeSync::Ready;
        if loading && host.state.tone() == HostTone::Online {
            return Vec::new();
        }
        let Some(text) = note_text(&host, spaces) else {
            return Vec::new();
        };
        let mut lines = vec![TailLine::HostNote(text.into())];
        lines.extend(HostAction::of(&host).map(TailLine::HostAction));
        lines
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{Host, HostId, HostKind, HostState};

    use super::*;
    use crate::test_support::prelude::*;
    use crate::test_support::press;

    type Case = (HostState, usize, Option<&'static str>);

    fn host(state: HostState) -> Host {
        Host {
            id: HostId::from("devbox"),
            name: "devbox".into(),
            kind: HostKind::Remote,
            state,
            endpoint: None,
        }
    }

    #[test]
    fn the_note_says_why_the_host_lists_nothing() {
        const CASES: &[Case] = &[
            (HostState::Down, 0, Some("devbox is offline.")),
            (HostState::Down, 2, Some("devbox is offline.")),
            (HostState::Up, 0, Some("No spaces on devbox yet.")),
            (
                HostState::NeedsRepair,
                0,
                Some("devbox: Needs pairing again."),
            ),
            (HostState::Probing, 0, None),
            (HostState::Up, 2, None),
        ];
        for &(state, spaces, note) in CASES {
            let said = note_text(&host(state), spaces);
            assert_eq!(said.as_deref(), note, "{state:?} {spaces}");
        }
    }

    #[gpui::test]
    fn a_host_to_pair_again_offers_its_settings(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::on_unpaired_host());
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        press(cx, "space-button");
        assert!(cx.debug_bounds("overview-retry").is_none(), "no retry");
        press(cx, "overview-host-settings");
        let asked = Command::OpenHostSettings(HostId::from("devbox"));
        assert_eq!(recorder.sent(), vec![asked]);
    }

    #[gpui::test]
    fn a_host_still_loading_is_not_called_empty(cx: &mut TestAppContext) {
        let cases = [(DemoShell::loading(), false), (DemoShell::empty(), true)];
        for (data, noted) in cases {
            let (_, _, cx) = open(&mut *cx, data);
            cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
            press(cx, "space-button");
            let note = cx.debug_bounds("overview-host-note");
            assert_eq!(note.is_some(), noted);
        }
    }

    #[gpui::test]
    fn an_offline_host_offers_retry(cx: &mut TestAppContext) {
        let (recorder, _, cx) = open(cx, DemoShell::showing_down_host());
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        press(cx, "space-button");
        press(cx, "overview-retry");
        let retried = Command::RetryHost(HostId::from("devbox"));
        assert_eq!(recorder.sent(), vec![retried]);
    }
}
