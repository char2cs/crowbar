mod list_view;
mod row_actions;
mod space_menu;
mod space_name;
mod space_row;
mod toggling;

use std::time::{Duration, Instant};

use sidebar::{DockSide, ProjectId};
use ui::{Glide, Motion, PopoverHandle, SPRING};

const SPAN: Duration = Duration::from_millis(320);
const SLIDE: f32 = 14.0;

#[derive(Debug)]
pub(crate) struct SpaceList {
    motion: Glide,
    menu: Option<ProjectId>,
    icon: Option<(ProjectId, PopoverHandle)>,
}

impl SpaceList {
    fn opening(
        now: Instant,
        motion: Motion,
    ) -> Self {
        let mut entry = Glide::resting(0.0, SPAN, SPRING);
        entry.go_to(1.0, now, motion);
        Self {
            motion: entry,
            menu: None,
            icon: None,
        }
    }

    fn menu_is_open_for(
        &self,
        project: &ProjectId,
    ) -> bool {
        self.menu.as_ref() == Some(project)
    }

    fn icon_handle(
        &self,
        project: &ProjectId,
    ) -> Option<&PopoverHandle> {
        let (edited, handle) = self.icon.as_ref()?;
        (edited == project).then_some(handle)
    }
}

pub(crate) fn tree_return() -> Glide {
    Glide::resting(1.0, SPAN, SPRING)
}

fn outer_offset(side: DockSide) -> f32 {
    match side {
        DockSide::Left => -SLIDE,
        DockSide::Right => SLIDE,
    }
}

#[cfg(test)]
mod tests {
    use sidebar::ProjectId;
    use ui::Motion;

    use super::*;

    #[test]
    fn a_list_at_rest_marks_no_row() {
        let list = SpaceList::opening(Instant::now(), Motion::reduced());
        let space = ProjectId::from("inv");
        assert!(!list.menu_is_open_for(&space));
        assert!(list.icon_handle(&space).is_none());
    }

    #[test]
    fn the_list_comes_from_the_side_the_sidebar_is_docked_on() {
        let cases = [(DockSide::Left, -SLIDE), (DockSide::Right, SLIDE)];
        for (side, offset) in cases {
            assert_eq!(outer_offset(side), offset, "{side:?}");
        }
    }
}
