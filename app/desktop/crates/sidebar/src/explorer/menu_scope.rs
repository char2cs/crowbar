pub(super) mod shell_answers;

use crate::explorer::menu_scope::shell_answers::ShellAnswers;

#[derive(Debug, Clone, Default)]
pub struct MenuScope {
    pub root: Option<String>,
    pub chat: Option<String>,
    pub local: bool,
    pub can_generate_image: bool,
    pub answers: ShellAnswers,
}
