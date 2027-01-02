use std::time::Instant;

use protocol::PaneId;
use ui::{Motion, Pose};

use crate::code_page::bar::standing::Standing;
use crate::workspace::tab::bar_tab::BarTab;
use crate::workspace::tab::shown::Shown;

type Tab = (BarTab, Pose);

#[derive(Default)]
pub(crate) struct Row {
    of: Option<PaneId>,
    standing: Vec<Standing>,
}

impl Row {
    pub(crate) fn follow(
        &mut self,
        (of, tabs): (Option<PaneId>, Vec<Tab>),
        now: Instant,
        motion: Motion,
    ) {
        if motion.is_reduced() || self.of != of {
            self.of = of;
            self.standing = tabs.into_iter().map(Standing::whole).collect();
            return;
        }
        let before = std::mem::take(&mut self.standing);
        let stand = |tab: Tab| {
            let held = before.iter().find(|held| held.tab.what == tab.0.what);
            match held.cloned() {
                Some(held) => held.staying(tab, now),
                None => Standing::opening(tab, now),
            }
        };
        self.standing = tabs.into_iter().map(stand).collect();
        let mut after = 0;
        for held in before {
            after = self.keep(held, after, now);
        }
    }

    fn keep(
        &mut self,
        held: Standing,
        after: usize,
        now: Instant,
    ) -> usize {
        if let Some(at) = self.place_of(&held.tab.what) {
            return at + 1;
        }
        let held = held.leaving(now);
        if !held.is_changing(now) {
            return after;
        }
        self.standing.insert(after, held);
        after + 1
    }

    pub(crate) fn place_of(
        &self,
        what: &Shown,
    ) -> Option<usize> {
        self.standing.iter().position(|held| held.tab.what == *what)
    }

    pub(crate) fn is_changing(
        &self,
        now: Instant,
    ) -> bool {
        self.standing.iter().any(|held| held.is_changing(now))
    }

    pub(crate) fn standing(&self) -> &[Standing] {
        &self.standing
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use ideshell::TabLook;

    use super::*;

    type Step = (&'static [&'static str], u64, &'static [&'static str]);

    const CASES: [Step; 7] = [
        (&["a", "b", "c"], 0, &["a", "b", "c"]),
        (&["a", "c"], 0, &["a", "-b", "c"]),
        (&["c"], 100, &["-a", "-b", "c"]),
        (&["b", "c"], 100, &["-a", "b", "c"]),
        (&["c", "b"], 0, &["-a", "c", "b"]),
        (&["c", "b", "d"], 300, &["c", "b", "d"]),
        (&[], 240, &["-c", "-b", "-d"]),
    ];

    fn tab(name: &str) -> Tab {
        let what = Shown::Tab(PaneId::new(name).unwrap());
        let look = TabLook::plain(name);
        (BarTab { what, look }, Pose::Off)
    }

    fn told(held: &Standing) -> String {
        let name = &held.tab.look.label;
        if held.is_leaving() {
            return format!("-{name}");
        }
        name.to_string()
    }

    #[test]
    fn a_tab_that_leaves_keeps_its_place_until_it_is_gone_and_comes_back_into_it() {
        let mut row = Row::default();
        let mut now = Instant::now();
        for (tabs, later, stands) in CASES {
            now += Duration::from_millis(later);
            let tabs = tabs.iter().map(|name| tab(name)).collect();
            let chat = PaneId::new("chat").ok();
            row.follow((chat, tabs), now, Motion::default());
            let told: Vec<_> = row.standing().iter().map(told).collect();
            assert_eq!(told, stands);
        }
        now += Duration::from_millis(240);
        row.follow(
            (PaneId::new("chat").ok(), Vec::new()),
            now,
            Motion::default(),
        );
        assert!(row.standing().is_empty());
    }
}
