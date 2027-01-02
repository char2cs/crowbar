use sheet::{Choice, Icon, Places, Sheet};
use sidebar::HostId;
use store::{EntryKind, FolderListing, ROOT_PATH};
use ui::IconName;

use crate::ask::purpose::Purpose;
use crate::ask::step::Step;
use crate::catalog::folders::Folders;

pub(crate) const FOLDERS: &str = "folders";
const HERE: &str = "here";
const UP: &str = "up";
const AGAIN: &str = "again";
const INTO: &str = "into ";

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct Browse {
    pub(crate) purpose: Purpose,
    pub(crate) host: HostId,
    pub(crate) path: String,
    shown: Option<Sheet>,
}

impl Browse {
    pub(crate) fn new(
        purpose: Purpose,
        host: HostId,
    ) -> Self {
        Self {
            purpose,
            host,
            path: ROOT_PATH.to_owned(),
            shown: None,
        }
    }

    pub(crate) fn folder_name(&self) -> &str {
        let trimmed = self.path.trim_end_matches('/');
        trimmed.rsplit('/').next().unwrap_or_default()
    }

    pub(crate) fn changed_sheet(
        &mut self,
        folders: &dyn Folders,
    ) -> Option<Sheet> {
        let sheet = self.sheet(folders);
        if self.shown.as_ref() == Some(&sheet) {
            return None;
        }
        self.shown = Some(sheet.clone());
        Some(sheet)
    }

    fn sheet(
        &self,
        folders: &dyn Folders,
    ) -> Sheet {
        let listing = folders.listing(&self.host, &self.path);
        let is_loaded = matches!(listing, Some(FolderListing::Loaded(_)));
        let here = is_loaded.then(|| choice((HERE, "Use this folder"), IconName::Check));
        let up = (self.path != ROOT_PATH).then(|| choice((UP, "Up"), IconName::CaretUp));
        let places = here.into_iter().chain(up).chain(listed(listing));
        Sheet::Places(Places {
            title: format!("{}: {}", self.purpose.title(), self.path),
            places: places.collect(),
            chosen: None,
            note: None,
        })
    }

    pub(crate) fn pick(
        &mut self,
        place: &str,
    ) -> Option<Step> {
        if let Some(path) = place.strip_prefix(INTO) {
            path.clone_into(&mut self.path);
            return Some(Step::Moved);
        }
        match place {
            HERE => Some(Step::Chosen),
            AGAIN => Some(Step::Asked),
            UP => {
                self.path = parent(&self.path);
                Some(Step::Moved)
            },
            _ => None,
        }
    }
}

fn parent(path: &str) -> String {
    let above = path.trim_end_matches('/').rsplit_once('/');
    let above = above
        .map(|(above, _)| above)
        .filter(|above| !above.is_empty());
    above.unwrap_or(ROOT_PATH).to_owned()
}

fn listed(listing: Option<FolderListing>) -> Vec<Choice> {
    match listing {
        None | Some(FolderListing::Loading) => {
            vec![choice(("loading", "Loading…"), IconName::DotsThree)]
        },
        Some(FolderListing::Failed(reason)) => vec![Choice {
            detail: Some(reason),
            ..choice((AGAIN, "Try again"), IconName::ArrowClockwise)
        }],
        Some(FolderListing::Loaded(entries)) => entries
            .iter()
            .filter(|entry| entry.kind == EntryKind::Folder)
            .map(|entry| {
                choice(
                    (&format!("{INTO}{}", entry.path), &entry.name),
                    IconName::Folder,
                )
            })
            .collect(),
    }
}

fn choice(
    (id, title): (&str, &str),
    icon: IconName,
) -> Choice {
    Choice {
        id: id.to_owned(),
        title: title.to_owned(),
        detail: None,
        icon: Some(Icon::of(icon)),
    }
}

#[cfg(test)]
mod tests {
    use sheet::Symbol;

    use super::*;
    use crate::test_support::disk::Disk;

    type Walk<'a> = (&'a str, &'a str, &'a [&'a str]);

    fn ids(
        browse: &Browse,
        disk: &Disk,
    ) -> Vec<String> {
        let Sheet::Places(shown) = browse.sheet(disk) else {
            return Vec::new();
        };
        shown.places.into_iter().map(|place| place.id).collect()
    }

    #[test]
    fn a_folder_is_walked_into_out_of_and_chosen() {
        let disk = Disk::default();
        disk.holds("/", &["work"]);
        disk.holds("/work", &["crowbar"]);
        let mut browse = Browse::new(Purpose::Space, HostId::from("box"));
        assert_eq!(ids(&browse, &disk), ["here", "into /work"]);
        let steps: [Walk<'_>; 4] = [
            ("into /work", "work", &["here", "up", "into /work/crowbar"]),
            ("into /work/crowbar", "crowbar", &["up", "loading"]),
            ("up", "work", &["here", "up", "into /work/crowbar"]),
            ("up", "", &["here", "into /work"]),
        ];
        for (place, name, shown) in steps {
            assert_eq!(browse.pick(place), Some(Step::Moved), "{place}");
            assert_eq!(browse.folder_name(), name);
            assert_eq!(ids(&browse, &disk), shown);
        }
        assert_eq!(browse.pick("here"), Some(Step::Chosen));
    }

    #[test]
    fn a_folder_that_cannot_be_read_can_be_asked_for_again() {
        let disk = Disk::default();
        disk.refuses("/", "Permission denied");
        let mut browse = Browse::new(Purpose::Space, HostId::from("box"));
        assert_eq!(ids(&browse, &disk), ["again"]);
        assert_eq!(browse.pick("again"), Some(Step::Asked));
        assert_eq!(browse.pick("loading"), None);
        assert!(browse.changed_sheet(&disk).is_some());
        assert_eq!(browse.changed_sheet(&disk), None);
    }

    fn icons(
        browse: &Browse,
        disk: &Disk,
    ) -> Vec<Symbol> {
        let Sheet::Places(shown) = browse.sheet(disk) else {
            return Vec::new();
        };
        let icons = shown.places.into_iter().filter_map(|place| place.icon);
        icons
            .filter_map(|icon| match icon {
                Icon::Symbol { name } => Some(name),
                Icon::Picture { .. } => None,
            })
            .collect()
    }

    #[test]
    fn every_choice_has_a_drawing() {
        const CASES: [(&str, [IconName; 2]); 3] = [
            ("up", [IconName::Check, IconName::Folder]),
            ("into /work", [IconName::CaretUp, IconName::ArrowClockwise]),
            ("into /other", [IconName::CaretUp, IconName::DotsThree]),
        ];
        let disk = Disk::default();
        disk.holds("/", &["work"]);
        disk.refuses("/work", "Permission denied");
        for (place, drawings) in CASES {
            let mut browse = Browse::new(Purpose::Space, HostId::from("box"));
            browse.pick(place);
            assert_eq!(icons(&browse, &disk), drawings.map(Symbol::of), "{place}");
        }
    }
}
