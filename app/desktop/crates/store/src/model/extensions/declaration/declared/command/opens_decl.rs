use keymap::Opens;
use serde::Deserialize;

use crate::extensions::declaration::declared::content::new_thread_decl::NewThreadDecl;

#[derive(Debug, Clone, PartialEq, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct OpensDecl {
    #[serde(default)]
    pub modal: String,
    #[serde(default)]
    pub on_close: String,
    #[serde(default)]
    pub when: String,
    #[serde(default)]
    pub new_thread: Option<NewThreadDecl>,
    #[serde(default)]
    pub ide_tab: String,
    #[serde(default)]
    pub sidebar: String,
    #[serde(default)]
    pub command: String,
}

impl OpensDecl {
    pub(crate) fn shell(&self) -> Option<Opens> {
        if !self.ide_tab.is_empty() {
            return Some(Opens::IdeTab(self.ide_tab.clone()));
        }
        (!self.sidebar.is_empty()).then(|| Opens::Sidebar(self.sidebar.clone()))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_declaration_names_the_tab_or_else_the_panel_the_shell_opens_itself() {
        let cases = [
            (
                r#"{"ideTab":"review"}"#,
                Some(Opens::IdeTab("review".into())),
            ),
            (
                r#"{"sidebar":"changes"}"#,
                Some(Opens::Sidebar("changes".into())),
            ),
            (r#"{"modal":"discard"}"#, None),
            ("{}", None),
        ];
        for (declared, opens) in cases {
            let decl: OpensDecl = serde_json::from_str(declared).unwrap();
            assert_eq!(decl.shell(), opens, "{declared}");
        }
    }
}
