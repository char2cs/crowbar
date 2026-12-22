use layout::Layout;
use protocol::{ExtensionStatus, KeyBinding, PaneId, ShellFrame, ThemeTokens};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::reconcile::Failures;

impl PaneHost {
    pub fn set_keybindings(
        &mut self,
        bindings: Vec<KeyBinding>,
    ) -> Result<()> {
        if self.keybindings == bindings {
            return Ok(());
        }
        self.keybindings = bindings;
        let frame = ShellFrame::Keybindings {
            bindings: self.keybindings.clone(),
        };
        self.panes
            .iter()
            .filter(|(_, runtime)| runtime.is_mounted())
            .try_for_each(|(id, _)| self.send(id, &frame))
    }

    pub fn set_theme(
        &mut self,
        tokens: ThemeTokens,
    ) -> Result<()> {
        if self.theme.as_ref() == Some(&tokens) {
            return Ok(());
        }
        let frame = ShellFrame::Theme {
            tokens: tokens.clone(),
        };
        self.theme = Some(tokens);
        self.panes
            .iter()
            .filter(|(_, runtime)| runtime.is_mounted())
            .try_for_each(|(id, _)| self.send(id, &frame))
    }

    pub fn extension_status(
        &mut self,
        status: &ExtensionStatus,
        reaches: &dyn Fn(&PaneId) -> bool,
        layout: &Layout,
    ) -> Result<()> {
        let owned: Vec<PaneId> = self
            .panes
            .iter()
            .filter(|(_, runtime)| {
                runtime.type_id.extension().as_ref() == Some(status.extension_id())
            })
            .filter(|(id, _)| reaches(id))
            .map(|(id, _)| id.clone())
            .collect();
        let mut failures = Failures::default();
        for pane in owned {
            failures.note(self.apply_status(&pane, status, layout));
        }
        failures.into_first().map_or(Ok(()), Err)
    }
}

#[cfg(test)]
mod tests {
    use protocol::{CommandId, DisplayText, ExtensionId, KeyChord, StatusKind};

    use crate::pane_host::reconcile::PaneDisplay;
    use crate::test_support::Fixture;

    use super::*;
    use crate::test_support::*;

    #[test]
    fn keybindings_reach_mounted_panes_now_and_later() {
        let mut f = fixture();
        let panes = [instance("p1", "core.chat")];
        f.sync(&panes, &["p1"], Some("p1"));
        let binding = KeyBinding::new(
            KeyChord::new("mod+k").unwrap(),
            CommandId::new("palette.open").unwrap(),
        );
        f.host.set_keybindings(vec![binding.clone()]).unwrap();
        assert!(
            frames_sent(&f.mock).is_empty(),
            "not mounted yet, nothing sent"
        );
        register(&mut f, "p1", "core.chat");
        assert!(
            frames_sent(&f.mock).contains(&ShellFrame::Keybindings {
                bindings: vec![binding.clone()]
            }),
            "sent on mount"
        );
        let before = frames_sent(&f.mock).len();
        f.host.set_keybindings(vec![binding]).unwrap();
        assert_eq!(
            frames_sent(&f.mock).len(),
            before,
            "the same bindings again send nothing"
        );
    }

    fn pages() -> Fixture {
        let mut f = fixture();
        let panes = [
            instance("a", "ext.git.review"),
            instance("b", "ext.git.review"),
            instance("c", "core.chat"),
        ];
        f.sync(&panes, &["a", "b", "c"], Some("a"));
        register(&mut f, "a", "ext.git.review");
        register(&mut f, "b", "ext.git.review");
        register(&mut f, "c", "core.chat");
        f
    }

    fn status_frames(f: &Fixture) -> usize {
        frames_sent(&f.mock)
            .into_iter()
            .filter(|frame| matches!(frame, ShellFrame::ExtensionStatus(_)))
            .count()
    }

    fn shown(
        f: &Fixture,
        pane: &str,
    ) -> PaneDisplay {
        f.host.display(&PaneId::new(pane).unwrap())
    }

    fn every(_: &PaneId) -> bool {
        true
    }

    fn error(message: &str) -> PaneDisplay {
        PaneDisplay::Error {
            message: message.into(),
        }
    }

    #[test]
    fn each_status_change_reaches_every_open_page_of_the_extension_and_sets_its_state() {
        let cases = [
            ("disabled", StatusKind::Disabled, Some("Off"), error("Off")),
            (
                "crashed",
                StatusKind::Unavailable,
                Some("crashed"),
                error("crashed"),
            ),
            (
                "needs approval",
                StatusKind::NeedsApproval,
                Some("Needs approval"),
                PaneDisplay::NeedsApproval {
                    message: "Needs approval".into(),
                },
            ),
            ("enabled", StatusKind::Running, None, PaneDisplay::Web),
        ];
        for (name, kind, reason, display) in cases {
            let mut f = pages();
            let reason = reason.map(|text| DisplayText::new(text).unwrap());
            let status = ExtensionStatus::new(ExtensionId::new("git").unwrap(), kind, reason);
            f.host.extension_status(&status, &every, &f.layout).unwrap();
            assert_eq!(status_frames(&f), 2, "{name}: one frame per open page");
            assert_eq!(shown(&f, "a"), display, "{name}: page a");
            assert_eq!(shown(&f, "b"), display, "{name}: page b");
            assert_eq!(shown(&f, "c"), PaneDisplay::Web, "{name}: others untouched");
        }
    }

    #[test]
    fn a_status_touches_only_the_pages_it_reaches() {
        let mut f = pages();
        let id = ExtensionId::new("git").unwrap();
        let status = ExtensionStatus::new(id, StatusKind::Disabled, None);
        let only_b = |pane: &PaneId| pane.as_str() == "b";
        f.host
            .extension_status(&status, &only_b, &f.layout)
            .unwrap();
        assert_eq!(status_frames(&f), 1);
        assert_eq!(shown(&f, "a"), PaneDisplay::Web);
        assert_eq!(shown(&f, "b"), error("extension Disabled"));
    }
}
