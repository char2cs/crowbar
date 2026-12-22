use crate::model::live::Entities;
use crate::model::live::FolderRecord;
use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::sidebar::rows::emission::owned_row::is_labelled;
use crate::model::sidebar::rows::spaces::kind::Kind;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct Target {
    pub(crate) id: String,
    pub(crate) project: String,
    pub(crate) folder: String,
    pub(crate) kind: Kind,
}

impl Target {
    pub(crate) fn chat(&self) -> Result<&str, PlanError> {
        match &self.kind {
            Kind::Folder => Err(PlanError::FolderHasNoChat),
            Kind::Chat => Ok(&self.id),
        }
    }
}

pub(crate) fn resolve(
    state: &State,
    id: &str,
) -> Option<Target> {
    state
        .hosts
        .iter()
        .find_map(|slot| resolve_in(&slot.store, id))
}

fn resolve_in(
    store: &Entities,
    id: &str,
) -> Option<Target> {
    if let Some(folder) = store.folders.get(id) {
        return Some(of((id, &folder.project_id, id), Kind::Folder));
    }
    if let Some(folder) = labelled_owner(store, id) {
        return Some(of(
            (&folder.id, &folder.project_id, &folder.id),
            Kind::Folder,
        ));
    }
    let chat = store.chats.get(id)?;
    let folder = store
        .threads
        .get(id)
        .map_or_default(|thread| thread.folder_id.clone());
    Some(of((id, &chat.project_id, &folder), Kind::Chat))
}

fn labelled_owner<'a>(
    store: &'a Entities,
    thread: &str,
) -> Option<&'a FolderRecord> {
    store
        .folders
        .values()
        .find(|folder| folder.for_thread == thread && !folder.detached && is_labelled(folder))
}

fn of(
    (id, project, folder): (&str, &str, &str),
    kind: Kind,
) -> Target {
    Target {
        id: id.to_owned(),
        project: project.to_owned(),
        folder: folder.to_owned(),
        kind,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    #[test]
    fn a_row_id_resolves_to_what_it_stands_for() {
        let (state, _) = state();
        let kind = |id: &str| resolve(&state, id).map(|target| target.kind);
        assert_eq!(kind("f"), Some(Kind::Folder));
        assert_eq!(kind("t"), Some(Kind::Chat));
        assert_eq!(kind("hc"), Some(Kind::Chat));
        assert_eq!(kind("nope"), None);
    }

    #[test]
    fn a_chat_acts_as_itself_and_a_folder_has_no_chat() {
        let (state, _) = state();
        assert_eq!(resolve(&state, "t").unwrap().chat().unwrap(), "t");
        assert!(resolve(&state, "f").unwrap().chat().is_err());
    }
}
