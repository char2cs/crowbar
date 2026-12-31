use protocol::PaneId;
use ptysession::Report;
use ui::{ToastContent, ToastKind};

const UNAVAILABLE: &str = "Terminal unavailable";
const TRY_AGAIN: &str = "Could not start the terminal. Try reopening the tab.";
const NOT_STOPPED: &str = "Stop the closed terminal";

#[derive(Debug, Clone, PartialEq)]
pub enum TerminalRequest {
    Event { pane: PaneId, event: crate::Event },
    Session { pane: PaneId, report: Report },
}

impl TerminalRequest {
    #[must_use]
    pub fn notice_of(report: &Report) -> Option<ToastContent> {
        let notice = match report {
            Report::Failed(_) => ToastContent::new(ToastKind::Error, TRY_AGAIN).titled(UNAVAILABLE),
            Report::StopFailed(words) => {
                ToastContent::new(ToastKind::Error, words.clone()).titled(NOT_STOPPED)
            },
            Report::Bound(_) | Report::Reattaching | Report::Gone => return None,
        };
        Some(notice)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_terminal_that_cannot_start_or_stop_is_told_in_plain_words() {
        let error = |text: &str, title: &str| {
            Some(ToastContent::new(ToastKind::Error, text.to_owned()).titled(title.to_owned()))
        };
        let cases = [
            (Report::Failed("500".into()), error(TRY_AGAIN, UNAVAILABLE)),
            (
                Report::StopFailed("injected".into()),
                error("injected", NOT_STOPPED),
            ),
            (Report::Bound("s1".into()), None),
            (Report::Gone, None),
        ];
        for (report, notice) in cases {
            assert_eq!(TerminalRequest::notice_of(&report), notice, "{report:?}");
        }
    }
}
