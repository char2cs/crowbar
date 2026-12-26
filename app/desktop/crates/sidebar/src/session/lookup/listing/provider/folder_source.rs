use crate::session::lookup::listing::provider::FolderPhase;

pub trait FolderSource {
    fn folder_phase(&self) -> FolderPhase;
    fn files_chat(&self) -> Option<String>;
    fn workspace_root(&self) -> Option<String>;
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::DemoShell;

    #[test]
    fn the_demo_folder_is_listed_under_a_root() {
        let data = DemoShell::reference();
        assert_eq!(data.folder_phase(), FolderPhase::Listed);
        assert_eq!(data.workspace_root().as_deref(), Some("/work/demo"));
        assert_eq!(data.files_chat(), None);
    }
}
