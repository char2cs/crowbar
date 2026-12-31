use protocol::{PaneId, ShellFrame, ShellPart, Surroundings, VisibleHeight};

use crate::error::Result;
use crate::pane_host::PaneHost;

impl PaneHost {
    pub fn set_shell_parts(
        &mut self,
        parts: Vec<ShellPart>,
    ) -> Result<()> {
        if self.around.parts == parts {
            return Ok(());
        }
        self.around.parts.clone_from(&parts);
        self.send_to_mounted(&ShellFrame::ShellDraws { parts })
    }

    pub fn set_surroundings(
        &mut self,
        surroundings: Surroundings,
    ) -> Result<()> {
        if self.around.surroundings.as_ref() == Some(&surroundings) {
            return Ok(());
        }
        self.around.surroundings = Some(surroundings.clone());
        self.send_to_mounted(&ShellFrame::Surroundings(surroundings))
    }

    pub fn set_visible_height(
        &mut self,
        visible: VisibleHeight,
    ) -> Result<()> {
        if self.around.visible_height == Some(visible) {
            return Ok(());
        }
        self.around.visible_height = Some(visible);
        self.send_to_mounted(&ShellFrame::VisibleHeight(visible))
    }

    pub(crate) fn send_around(
        &self,
        pane: &PaneId,
    ) -> Result<()> {
        self.around
            .frames()
            .iter()
            .try_for_each(|frame| self.send(pane, frame))
    }
}

#[cfg(test)]
mod tests {
    use protocol::{DeviceTrait, Lifecycle, SafeArea};

    use super::*;
    use crate::test_support::*;

    fn notched() -> Surroundings {
        let safe_area = SafeArea {
            bottom: 34.0,
            ..SafeArea::default()
        };
        Surroundings {
            safe_area,
            traits: vec![DeviceTrait::HardwareKeyboard],
        }
    }

    fn visible(height: f32) -> VisibleHeight {
        VisibleHeight {
            height,
            duration: 0.25,
            keyboard: height < 800.0,
        }
    }

    fn surround(
        f: &mut Fixture,
        height: f32,
    ) {
        let parts = vec![ShellPart::Header, ShellPart::Models];
        f.host.set_shell_parts(parts).unwrap();
        f.host.set_surroundings(notched()).unwrap();
        f.host.set_visible_height(visible(height)).unwrap();
    }

    fn is_mount(frame: &ShellFrame) -> bool {
        matches!(frame, ShellFrame::Lifecycle { event, .. } if *event == Lifecycle::Mount)
    }

    fn is_around(frame: &ShellFrame) -> bool {
        matches!(
            frame,
            ShellFrame::ShellDraws { .. }
                | ShellFrame::Surroundings(_)
                | ShellFrame::VisibleHeight(_)
        )
    }

    fn told(f: &Fixture) -> Vec<ShellFrame> {
        let sent = frames_sent(&f.mock).into_iter();
        sent.filter(is_around).collect()
    }

    #[test]
    fn a_page_hears_what_the_shell_draws_and_leaves_free_before_it_mounts_and_once_per_change() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        surround(&mut f, 800.0);
        assert!(told(&f).is_empty(), "not mounted yet");
        register(&mut f, "p1", "core.chat");
        let parts = vec![ShellPart::Header, ShellPart::Models];
        let mut expected = vec![
            ShellFrame::ShellDraws { parts },
            ShellFrame::Surroundings(notched()),
            ShellFrame::VisibleHeight(visible(800.0)),
        ];
        assert_eq!(told(&f), expected);
        let sent = frames_sent(&f.mock);
        assert_eq!(sent.iter().position(is_mount), Some(3), "before the mount");
        surround(&mut f, 800.0);
        surround(&mut f, 460.0);
        expected.push(ShellFrame::VisibleHeight(visible(460.0)));
        assert_eq!(told(&f), expected, "only the height changed");
    }

    #[test]
    fn a_shell_that_draws_nothing_tells_a_page_nothing() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        register(&mut f, "p1", "core.chat");
        assert_eq!(told(&f), []);
    }
}
