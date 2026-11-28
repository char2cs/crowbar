use std::rc::Rc;

use gpui::App;
use sidebar::{Command, Error, Project, ProjectTree, Row};

use crate::sidebar::Sidebar;

pub(crate) type Listed = Rc<[(Project, ProjectTree)]>;

impl Sidebar {
    pub(super) fn listed(&mut self) -> Listed {
        if let Some(listed) = &self.listed {
            return Rc::clone(listed);
        }
        let projects = self.data.projects().into_iter();
        let spaces: Vec<(Project, ProjectTree)> = projects
            .map(|project| {
                let tree = self.data.tree(&project.id);
                (project, tree)
            })
            .collect();
        let rows = spaces.iter().flat_map(|(_, tree)| tree.rows.iter());
        let rows: Vec<Row> = rows.cloned().collect();
        self.tree.reconcile(&rows);
        self.folds.forget_gone(&rows);
        let listed: Listed = spaces.into();
        self.listed = Some(Rc::clone(&listed));
        listed
    }

    pub(crate) fn data_moved(
        &mut self,
        cx: &App,
    ) {
        self.listed = None;
        self.follow_space(cx);
    }

    pub(crate) fn dispatch(
        &mut self,
        command: Command,
        cx: &App,
    ) -> Result<(), Error> {
        let sent = self.sink.dispatch(command);
        self.data_moved(cx);
        sent
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn rows_are_read_again_only_after_a_change(cx: &mut TestAppContext) {
        let (recorder, sidebar, cx) = open(cx, DemoShell::rich());
        let read = recorder.trees_read();
        for _ in 0..3 {
            sidebar.update(cx, |_, cx| cx.notify());
            cx.run_until_parked();
        }
        assert_eq!(recorder.trees_read(), read, "a redraw reads nothing");
        sidebar.update(cx, Sidebar::data_changed);
        cx.run_until_parked();
        assert!(recorder.trees_read() > read, "a change is read");
    }
}
