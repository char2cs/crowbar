use gpui::{
    AnyElement, Context, Div, Hsla, InteractiveElement, IntoElement, ParentElement, SharedString,
    StatefulInteractiveElement, Styled, div, px,
};
use sidebar::{Command, Host, HostTone, Intent, ScopeSync};
use ui::{IconName, Surface, Theme};

use crate::column::space_list::list_view::action_row;
use crate::sidebar::{Sidebar, TEXT_SMALL};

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
    pub(super) fn host_notes(
        &self,
        spaces: usize,
        cx: &mut Context<'_, Self>,
    ) -> Vec<AnyElement> {
        let shown = self.data.shown_host();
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
        let muted = Theme::of(cx).palette(Surface::Chrome).muted_foreground();
        let said = note(text, muted).debug_selector(|| "space-list-host-note".into());
        let mut rows = vec![said.into_any_element()];
        rows.extend(Self::host_action(&host, cx));
        rows
    }

    fn host_action(
        host: &Host,
        cx: &mut Context<'_, Self>,
    ) -> Option<AnyElement> {
        let (row, command) = match host.state.tone() {
            HostTone::Offline => (
                ("space-list-retry", IconName::ArrowCounterClockwise, "Retry"),
                Command::RetryHost(host.id.clone()),
            ),
            HostTone::NeedsAttention => (
                ("space-list-host-settings", IconName::Gear, "Host settings"),
                Command::OpenHostSettings(host.id.clone()),
            ),
            HostTone::Online | HostTone::Unsettled => return None,
        };
        let action = action_row(row, cx).on_click(cx.listener(move |this, _, window, cx| {
            this.apply(Intent::Send(command.clone()), window, cx);
        }));
        Some(action.into_any_element())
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
        press(cx, "space-button");
        assert!(cx.debug_bounds("space-list-retry").is_none(), "no retry");
        press(cx, "space-list-host-settings");
        let asked = Command::OpenHostSettings(HostId::from("devbox"));
        assert_eq!(recorder.sent(), vec![asked]);
    }

    #[gpui::test]
    fn a_host_still_loading_is_not_called_empty(cx: &mut TestAppContext) {
        let cases = [(DemoShell::loading(), false), (DemoShell::empty(), true)];
        for (data, noted) in cases {
            let (_, _, cx) = open(&mut *cx, data);
            press(cx, "space-button");
            let note = cx.debug_bounds("space-list-host-note");
            assert_eq!(note.is_some(), noted);
        }
    }
}
