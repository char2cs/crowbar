use protocol::ShellFrame;

use crate::error::Result;
use crate::pane_host::PaneHost;

impl PaneHost {
    pub fn set_agents_revision(
        &mut self,
        revision: u64,
    ) -> Result<()> {
        if self.agents_revision == revision {
            return Ok(());
        }
        self.agents_revision = revision;
        self.panes
            .iter()
            .filter(|(_, runtime)| runtime.is_mounted())
            .try_for_each(|(id, _)| self.send(id, &ShellFrame::AgentsChanged))
    }
}

#[cfg(test)]
mod tests {
    use protocol::ShellFrame;

    use crate::test_support::*;

    fn told(f: &Fixture) -> usize {
        frames_sent(&f.mock)
            .into_iter()
            .filter(|frame| *frame == ShellFrame::AgentsChanged)
            .count()
    }

    #[test]
    fn a_mounted_pane_hears_of_each_save_once() {
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        f.host.set_agents_revision(1).unwrap();
        register(&mut f, "p1", "core.chat");
        assert_eq!(told(&f), 0, "a page mounted after a save reads it itself");
        f.host.set_agents_revision(1).unwrap();
        assert_eq!(told(&f), 0, "nothing saved since");
        f.host.set_agents_revision(2).unwrap();
        f.host.set_agents_revision(2).unwrap();
        assert_eq!(told(&f), 1);
    }
}
