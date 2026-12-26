use serde::Serialize;
use store::ProjectsLoad;

use crate::system::automation::report::snapshot::overlay::cover::Cover;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "kebab-case")]
pub(crate) enum Screen {
    Starting,
    Onboarding,
    SpacesLoading,
    SpacesFailed,
    Workbench,
}

impl Screen {
    pub(crate) fn of(
        cover: Option<Cover>,
        spaces: ProjectsLoad,
    ) -> Self {
        match cover {
            Some(Cover::Startup) => return Self::Starting,
            Some(Cover::Onboarding) => return Self::Onboarding,
            None => {},
        }
        match spaces {
            ProjectsLoad::Failed => Self::SpacesFailed,
            ProjectsLoad::Loading => Self::SpacesLoading,
            ProjectsLoad::Loaded => Self::Workbench,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_covering_screens_win_in_the_order_the_window_stacks_them() {
        let cases = [
            (Some(Cover::Startup), ProjectsLoad::Failed, Screen::Starting),
            (
                Some(Cover::Onboarding),
                ProjectsLoad::Failed,
                Screen::Onboarding,
            ),
            (None, ProjectsLoad::Failed, Screen::SpacesFailed),
            (None, ProjectsLoad::Loading, Screen::SpacesLoading),
            (None, ProjectsLoad::Loaded, Screen::Workbench),
        ];
        for (cover, spaces, expected) in cases {
            assert_eq!(Screen::of(cover, spaces), expected, "{cover:?} {spaces:?}");
        }
    }

    #[test]
    fn a_screen_is_named_in_kebab_case() {
        let text = serde_json::to_string(&Screen::SpacesFailed).unwrap();
        assert_eq!(text, r#""spaces-failed""#);
    }
}
