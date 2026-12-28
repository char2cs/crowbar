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
        IDE_TAB => format!("{title} tab"),
        DECORATION => format!("{title} decoration"),
        ACTION => format!("{title} action"),
        VIEW => format!("{title} view"),
        SIDEBAR => format!("{title} sidebar panel"),
        MODAL => format!("{title} dialog"),
        COMMAND => format!("{title} command"),
        ATTACHMENT_TYPE => format!("{title} attachment type"),
        BLOCK_RENDERER => format!("{title} block renderer"),
        SETTING => format!("{title} setting"),
        SETTING_PAGE => format!("{title} settings page"),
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
            ("decoration", "Branch", "Branch decoration"),
            ("action", "Pull", "Pull action"),
            ("ide-tab", "Workflows", "Workflows tab"),
            ("view", "graph", "graph view"),
            ("sidebar", "Git", "Git sidebar panel"),
            ("modal", "Remove", "Remove dialog"),
            ("command", "Sync", "Sync command"),
            ("attachment-type", "Diff", "Diff attachment type"),
            ("block-renderer", "mermaid", "mermaid block renderer"),
            ("setting", "Font", "Font setting"),
            ("setting-page", "Git", "Git settings page"),
            ("later", "Thing", "Thing"),
        ];
        for (kind, title, expected) in cases {
            assert_eq!(add_sentence(&add(kind, title)), expected, "{kind}");
        }
    }
}
