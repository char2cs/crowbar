use crate::extensions::declaration::permissions::add_view::AddView;

const FOLDER: &str = "folder";
const IDE_TAB: &str = "ide-tab";
const DECORATION: &str = "decoration";
const ACTION: &str = "action";
const VIEW: &str = "view";
const SIDEBAR: &str = "sidebar";
const MODAL: &str = "modal";
const COMMAND: &str = "command";
const ATTACHMENT_TYPE: &str = "attachment-type";
const BLOCK_RENDERER: &str = "block-renderer";
const SETTING: &str = "setting";
const SETTING_PAGE: &str = "setting-page";

pub(crate) fn add_sentence(add: &AddView) -> String {
    let title = &add.title;
    match add.kind.as_str() {
        FOLDER => "Folders it owns".to_owned(),
        IDE_TAB => format!("A {title} tab"),
        DECORATION => format!("A {title} decoration"),
        ACTION => format!("A {title} action"),
        VIEW => format!("A {title} view"),
        SIDEBAR => format!("A {title} sidebar panel"),
        MODAL => format!("A {title} dialog"),
        COMMAND => format!("A {title} command"),
        ATTACHMENT_TYPE => format!("A {title} attachment type"),
        BLOCK_RENDERER => format!("A {title} block renderer"),
        SETTING => format!("A {title} setting"),
        SETTING_PAGE => format!("A {title} settings page"),
        _ => title.clone(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn add(
        kind: &str,
        title: &str,
    ) -> AddView {
        AddView {
            kind: kind.to_owned(),
            title: title.to_owned(),
        }
    }

    #[test]
    fn each_kind_the_engine_emits_reads_as_one_line() {
        let cases = [
            ("folder", "owner", "Folders it owns"),
            ("decoration", "Branch", "A Branch decoration"),
            ("action", "Pull", "A Pull action"),
            ("ide-tab", "Workflows", "A Workflows tab"),
            ("view", "graph", "A graph view"),
            ("sidebar", "Git", "A Git sidebar panel"),
            ("modal", "Remove", "A Remove dialog"),
            ("command", "Sync", "A Sync command"),
            ("attachment-type", "Diff", "A Diff attachment type"),
            ("block-renderer", "mermaid", "A mermaid block renderer"),
            ("setting", "Font", "A Font setting"),
            ("setting-page", "Git", "A Git settings page"),
            ("later", "Thing", "Thing"),
        ];
        for (kind, title, expected) in cases {
            assert_eq!(add_sentence(&add(kind, title)), expected, "{kind}");
        }
    }
}
