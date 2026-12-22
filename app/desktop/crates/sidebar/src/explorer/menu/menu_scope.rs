use crate::explorer::menu::folder_writes::FolderWrites;
use crate::explorer::menu::shell_answers::ShellAnswers;

#[derive(Debug, Clone, Default)]
pub struct MenuScope {
    pub root: Option<String>,
    pub chat: Option<String>,
    pub local: bool,
    pub writes: FolderWrites,
    pub can_generate_image: bool,
    pub answers: ShellAnswers,
}
