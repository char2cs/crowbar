use crate::column::overview::host::host_action::HostAction;

use gpui::{
    Div, FontWeight, Hsla, InteractiveElement, ParentElement, SharedString, Stateful, Styled, div,
    px,
};
use sidebar::{Host, HostState, HostTone};
use ui::{ClickTarget as _, Icon, IconName, Surface, Theme};

use crate::column::overview::space::TailLine;
use crate::panels::{row_shell, washed_on_hover};
use crate::sidebar::{ICON_LARGE, SCALED_BODY, SCALED_SMALL, Sidebar};

const MARGIN_X: f32 = 12.0;
const TOP: f32 = 12.0;
const BOTTOM: f32 = 2.0;

pub(in crate::column::overview) fn note(
    text: impl Into<SharedString>,
    ink: Hsla,
) -> Div {
    div()
        .flex_none()
        .mx(px(MARGIN_X))
        .mt(px(TOP))
        .mb(px(BOTTOM))
        .text_size(SCALED_SMALL)
        .text_color(ink)
        .child(text.into())
}

pub(in crate::column::overview) fn action_row(
    (selector, icon, label): (&'static str, IconName, &'static str),
    theme: &Theme,
) -> Stateful<Div> {
    let palette = &theme.palette(Surface::Chrome);
    let label = div()
        .text_size(SCALED_BODY)
        .font_weight(FontWeight::MEDIUM)
        .child(label);
    washed_on_hover(row_shell(selector.into(), 0, palette), palette)
        .debug_selector(move || selector.into())
        .flex_none()
        .cursor_pointer()
        .click_target()
        .child(Icon::new(icon).size(ICON_LARGE))
        .child(label)
}

fn note_text(
    host: &Host,
    spaces: usize,
) -> Option<String> {
    let name = &host.name;
    if host.state == HostState::UpdateRequired {
        return Some(host.state.label().to_owned());
    }
    match host.state.tone() {
        HostTone::Offline => Some(format!("{name} is offline.")),
        HostTone::NeedsAttention => Some(format!("{name}: {}.", host.state.label())),
        HostTone::Online if spaces == 0 => Some(format!("No spaces on {name} yet.")),
        HostTone::Online | HostTone::Unsettled => None,
    }
}

impl Sidebar {
    pub(in crate::column::overview) fn host_note_lines(
        &self,
        spaces: usize,
    ) -> Vec<TailLine> {
        let shown = self.data.shown_host();
        let mut hosts = self.data.hosts().into_iter();
        let Some(host) = hosts.find(|host| Some(&host.id) == shown.as_ref()) else {
            return Vec::new();
        };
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
    use sidebar::{Host, HostId, HostKind};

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
            (
                HostState::UpdateRequired,
                0,
                Some("Update Crowbar on this host"),
            ),
            (
                HostState::UpdateRequired,
                2,
                Some("Update Crowbar on this host"),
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

    #[gpui::test]
    fn a_shown_host_not_heard_from_never_calls_it_empty(cx: &mut TestAppContext) {
        let cases = [(HostState::Up, true), (HostState::Down, false)];
        for (state, waits) in cases {
            let data = DemoShell::on_empty_host().with_remote(state);
            let (recorder, sidebar, cx) = open(&mut *cx, data);
            cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
            recorder.keep_loading("devbox");
            press(cx, "space-button");
            let skeleton = cx.debug_bounds("sidebar-skeleton").is_some();
            let note = cx.debug_bounds("overview-host-note").is_some();
            assert_eq!((skeleton, note), (waits, !waits), "{state:?}");
            let retry = cx.debug_bounds("overview-retry").is_some();
            assert_eq!(retry, !waits, "{state:?}");
            recorder.finish_loading();
            sidebar.update(cx, Sidebar::data_changed);
            cx.run_until_parked();
            assert!(cx.debug_bounds("sidebar-skeleton").is_none(), "{state:?}");
            assert!(cx.debug_bounds("overview-host-note").is_some(), "{state:?}");
        }
    }
}
