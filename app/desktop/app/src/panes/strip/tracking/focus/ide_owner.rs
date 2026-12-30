use daemonapi::IdeOwner;
use layout::{Layout, PaneGroup, PaneInstance, Tab};
use protocol::{PaneId, Params};

use crate::error::Result;
use crate::panes::surface::kinds::core::core_panes::{FOLDER_ID, SPACE_ID, THREAD_ID};
use crate::panes::surface::kinds::extension::extension_view::params::marks_view;

pub(crate) fn owner_of_params(params: &Params) -> Option<String> {
    if let Some(thread) = params.get(THREAD_ID) {
        return Some(thread.to_owned());
    }
    let (space, folder) = (params.get(SPACE_ID)?, params.get(FOLDER_ID)?);
    Some(row_key(space, folder))
}

pub(crate) fn owner_params(owner: &str) -> Result<Params> {
    let params = Params::default();
    let params = match IdeOwner::parse(owner) {
        IdeOwner::Thread(thread) => params.with(THREAD_ID, thread)?,
        IdeOwner::Row { space, folder } => params.with(FOLDER_ID, folder)?.with(SPACE_ID, space)?,
    };
    Ok(params)
}

pub(crate) fn owner_of_pane(
    layout: &Layout,
    pane: &PaneId,
) -> Option<String> {
    let tab = layout.tab_of(pane)?;
    let host = tab.group_of(pane).and_then(PaneGroup::chat);
    let instance = layout.pane(host.unwrap_or(pane))?;
    owner_of_params(&instance.params).or_else(|| page_owner(tab.space(), instance))
}

pub(crate) fn owner_of_tab(
    layout: &Layout,
    tab: &Tab,
) -> Option<String> {
    owner_of_pane(layout, tab.focused()?)
}

pub(crate) fn focused_owner(
    layout: &Layout,
    space: &str,
) -> Option<String> {
    owner_of_tab(layout, layout.showing(space)?)
}

fn page_owner(
    space: &str,
    page: &PaneInstance,
) -> Option<String> {
    let folder = page.params.get(FOLDER_ID)?;
    let shown = marks_view(&page.params) && !space.is_empty();
    shown.then(|| row_key(space, folder))
}

fn row_key(
    space: &str,
    folder: &str,
) -> String {
    let owner = IdeOwner::Row {
        space: space.to_owned(),
        folder: folder.to_owned(),
    };
    owner.key()
}

#[cfg(test)]
mod tests {
    use super::*;

    type Written = (&'static str, &'static [(&'static str, &'static str)]);

    const OWNERS: [Written; 2] = [
        ("t1", &[("threadId", "t1")]),
        ("row:p1:f1", &[("folderId", "f1"), ("spaceId", "p1")]),
    ];

    fn params(pairs: &[(&str, &str)]) -> Params {
        pairs.iter().fold(Params::default(), |held, (key, value)| {
            held.with(*key, *value).unwrap()
        })
    }

    #[test]
    fn an_owner_is_written_into_a_pane_s_params_and_read_back_from_them() {
        for (owner, pairs) in OWNERS {
            assert_eq!(owner_params(owner).unwrap(), params(pairs), "{owner}");
            assert_eq!(owner_of_params(&params(pairs)).as_deref(), Some(owner));
        }
    }

    #[test]
    fn a_draft_is_its_thread_s_and_a_folder_alone_is_no_owner() {
        let draft = params(&[("threadId", "d"), ("folderId", "f"), ("spaceId", "p")]);
        assert_eq!(owner_of_params(&draft).as_deref(), Some("d"));
        assert_eq!(owner_of_params(&params(&[("folderId", "f")])), None);
    }
}
