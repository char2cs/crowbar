use std::rc::Rc;

use gpui::App;
use protocol::HostId;
use sidebar::{Activity, Attention, Project, Row, RowKind, ScopeSync};
use threadview::Source;
use welcome::{Space, Spaces, Threads};

use crate::phone::shown::ports::hosts::Hosts;

pub(super) struct ArrivedSpaces {
    pub(super) places: Rc<dyn Source>,
    pub(super) hosts: Rc<dyn Hosts>,
}

impl Spaces for ArrivedSpaces {
    fn arrived_from(
        &self,
        host: &HostId,
        _: &App,
    ) -> Option<Vec<Space>> {
        let host = sidebar::HostId::from(host.as_str());
        let is_read = self.places.sync_on(&host) == ScopeSync::Ready;
        let spaces = is_read.then(|| self.places.projects_on(&host))?;
        Some(spaces.into_iter().map(|space| self.space(space)).collect())
    }
}

impl ArrivedSpaces {
    fn space(
        &self,
        space: Project,
    ) -> Space {
        let rows = self.places.tree(&space.id).rows;
        Space {
            theme: self.hosts.theme(Some(space.id.as_str())),
            threads: counted(&rows),
            id: space.id.as_str().to_owned(),
            name: space.name,
        }
    }
}

fn counted(rows: &[Row]) -> Threads {
    let threads = || rows.iter().filter(|row| row.kind == RowKind::Chat);
    let working = threads().filter(|row| row.activity == Activity::Working);
    let waiting = threads().filter(|row| row.attention == Attention::Needed);
    Threads {
        all: threads().count(),
        working: working.count(),
        waiting: waiting.count(),
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::DemoShell;

    use super::*;
    use crate::phone::shown::test_support::desk::Desk;

    fn arrived(
        demo: DemoShell,
        cx: &mut TestAppContext,
    ) -> Option<Vec<Space>> {
        let desk = Rc::new(Desk::of(demo));
        let arrived = ArrivedSpaces {
            places: Rc::clone(&desk) as _,
            hosts: desk,
        };
        let local = HostId::new("local").unwrap();
        cx.update(|cx| arrived.arrived_from(&local, cx))
    }

    #[gpui::test]
    fn the_spaces_of_a_host_arrive_once_it_is_read(cx: &mut TestAppContext) {
        assert_eq!(arrived(DemoShell::loading(), cx), None);
        let spaces = arrived(DemoShell::rich(), cx).unwrap();
        let sum = |count: fn(&Threads) -> usize| -> usize {
            spaces.iter().map(|space| count(&space.threads)).sum()
        };
        let (all, working) = (sum(|threads| threads.all), sum(|threads| threads.working));
        assert!(all > working && working > 0, "{spaces:?}");
    }
}
