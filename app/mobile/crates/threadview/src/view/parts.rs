use std::collections::HashSet;
use std::rc::Rc;

use gpui::{App, Entity};
use sidebar::{RowId, Sink};
use ui::ToastQueue;

use crate::catalog::clock::Clock;
use crate::catalog::extensions::Extensions;
use crate::catalog::folders::Folders;
use crate::catalog::source::Source;

pub type Opened = Rc<dyn Fn(&App) -> HashSet<RowId>>;

pub struct Parts {
    pub data: Rc<dyn Source>,
    pub commands: Rc<dyn Sink>,
    pub extensions: Rc<dyn Extensions>,
    pub folders: Rc<dyn Folders>,
    pub opened: Opened,
    pub clock: Rc<dyn Clock>,
    pub toasts: Entity<ToastQueue>,
}

impl std::fmt::Debug for Parts {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter.debug_struct("Parts").finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::disk::Disk;
    use crate::test_support::shell::Shell;

    #[gpui::test]
    fn they_print_nothing_of_what_they_hold(cx: &mut TestAppContext) {
        let shell = Rc::new(Shell::new(Vec::new()));
        let executor = cx.executor();
        let parts = Parts {
            data: Rc::clone(&shell) as _,
            commands: Rc::clone(&shell) as _,
            extensions: shell,
            folders: Rc::new(Disk::default()),
            opened: Rc::new(|_| HashSet::new()),
            clock: Rc::new(move || executor.now()),
            toasts: gpui::AppContext::new(cx, |_| ToastQueue::new(ui::ToastPlacement::default())),
        };
        assert_eq!(format!("{parts:?}"), "Parts { .. }");
    }
}
