use crate::live::State;
use crate::live::fleet::HostNotes;
use crate::live::held::{IconCache, SpaceChoices, ViewedFiles};

impl State {
    pub(crate) fn keep_files_beside(
        &mut self,
        notes: &HostNotes,
    ) {
        let directory = notes.directory();
        self.icons = IconCache::in_dir(directory.join("space-icons"));
        self.viewed = ViewedFiles::in_dir(&directory);
        self.spaces = SpaceChoices::beside(notes);
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use crate::test_support::{FakeFiles, desk_on, state};

    #[test]
    fn the_choices_saved_beside_the_host_notes_are_read_back() {
        let files = Arc::new(FakeFiles::default());
        files.put("/state/chosen-spaces.json", br#"{"host":"box"}"#);
        let (mut state, _) = state();
        state.keep_files_beside(&desk_on(&files).notes);
        assert_eq!(state.spaces.host(), Some("box"));
    }
}
