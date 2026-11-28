use sidebar::ScopeSync;
use store::ProjectsLoad;

use crate::shell::shell_view::events::first_run::local_host::LocalHost;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Landing {
    Home,
    Loading,
    FirstRun,
}

pub(crate) fn landing_for(
    spaces: usize,
    reads: (ScopeSync, ProjectsLoad),
    local: LocalHost,
) -> Landing {
    if spaces > 0 || local == LocalHost::Absent {
        return Landing::Home;
    }
    match reads {
        (ScopeSync::Ready, _) => Landing::FirstRun,
        (ScopeSync::Pending, ProjectsLoad::Loading) => Landing::Loading,
        (ScopeSync::Pending, ProjectsLoad::Loaded | ProjectsLoad::Failed) => Landing::Home,
    }
}

pub(crate) fn space_name(folder: &str) -> Option<String> {
    folder
        .trim_end_matches(['/', '\\'])
        .rsplit(['/', '\\'])
        .next()
        .filter(|name| !name.is_empty())
        .map(str::to_owned)
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (usize, (ScopeSync, ProjectsLoad), LocalHost, Landing);

    const LANDINGS: &[Case] = &[
        (
            1,
            (ScopeSync::Pending, ProjectsLoad::Loading),
            LocalHost::Present,
            Landing::Home,
        ),
        (
            0,
            (ScopeSync::Ready, ProjectsLoad::Loaded),
            LocalHost::Present,
            Landing::FirstRun,
        ),
        (
            0,
            (ScopeSync::Pending, ProjectsLoad::Loading),
            LocalHost::Present,
            Landing::Loading,
        ),
        (
            0,
            (ScopeSync::Pending, ProjectsLoad::Loaded),
            LocalHost::Present,
            Landing::Home,
        ),
        (
            0,
            (ScopeSync::Pending, ProjectsLoad::Failed),
            LocalHost::Present,
            Landing::Home,
        ),
        (
            0,
            (ScopeSync::Ready, ProjectsLoad::Loaded),
            LocalHost::Absent,
            Landing::Home,
        ),
    ];

    #[test]
    fn the_landing_waits_for_the_space_list_of_this_computer() {
        for &(spaces, reads, local, expected) in LANDINGS {
            let landing = landing_for(spaces, reads, local);
            assert_eq!(landing, expected, "{spaces} {reads:?} {local:?}");
        }
    }

    #[test]
    fn a_space_is_named_after_its_folder() {
        const CASES: &[(&str, Option<&str>)] = &[
            ("/home/me/code", Some("code")),
            ("/home/me/code/", Some("code")),
            ("C:\\work\\app", Some("app")),
            ("/", None),
            ("", None),
        ];
        for &(folder, expected) in CASES {
            assert_eq!(space_name(folder).as_deref(), expected, "{folder:?}");
        }
    }
}
