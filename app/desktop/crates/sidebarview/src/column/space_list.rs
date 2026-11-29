mod chip_motion;
mod hit_row;
mod host_bar;
mod host_chip;
mod host_note;
mod list_view;
mod row_actions;
mod search_field;
mod space_menu;
mod space_name;
mod space_row;
mod toggling;

pub(crate) use host_chip::host_icon;

use std::rc::Rc;
use std::time::{Duration, Instant};

use gpui::{Entity, Subscription};
use sidebar::{DockSide, HostId, ProjectId, SearchHit, SearchIndex};
use ui::{Glide, Motion, PopoverHandle, SPRING, TextInput};

const SPAN: Duration = Duration::from_millis(320);
const SLIDE: f32 = 14.0;

#[derive(Debug)]
pub(crate) struct SpaceList {
    query: Entity<TextInput>,
    index: Option<SearchIndex>,
    indexed: Option<(u64, HostId)>,
    hits: Option<Rc<[SearchHit]>>,
    _typed: Subscription,
    motion: Glide,
    menu: Option<ProjectId>,
    icon: Option<(ProjectId, PopoverHandle)>,
}

impl SpaceList {
    fn opening(
        (query, typed): (Entity<TextInput>, Subscription),
        now: Instant,
        motion: Motion,
    ) -> Self {
        let mut entry = Glide::resting(0.0, SPAN, SPRING);
        entry.go_to(1.0, now, motion);
        Self {
            query,
            index: None,
            indexed: None,
            hits: None,
            _typed: typed,
            motion: entry,
            menu: None,
            icon: None,
        }
    }

    fn match_query(
        &mut self,
        query: &str,
    ) {
        let index = self.index.as_ref();
        let found = || index.map_or_else(Vec::new, |index| index.matching(query));
        self.hits = (!query.is_empty()).then(|| found().into());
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
    use super::*;

    #[test]
    fn the_list_comes_from_the_side_the_sidebar_is_docked_on() {
        let cases = [(DockSide::Left, -SLIDE), (DockSide::Right, SLIDE)];
        for (side, offset) in cases {
            assert_eq!(outer_offset(side), offset, "{side:?}");
        }
    }
}
