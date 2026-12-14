use crate::extensions::add_view::AddView;

const FOLDER: &str = "folder";

pub(crate) fn add_sentence(add: &AddView) -> String {
    let title = &add.title;
    match add.kind.as_str() {
        FOLDER => "Folders it owns".to_owned(),
        "ide-tab" => format!("A {title} tab"),
        "decoration" => format!("A {title} decoration"),
        "action" => format!("A {title} action"),
        "view" => format!("A {title} view"),
        "sidebar" => format!("A {title} sidebar panel"),
        "modal" => format!("A {title} dialog"),
        "command" => format!("A {title} command"),
        "attachment-type" => format!("A {title} attachment type"),
        "block-renderer" => format!("A {title} block renderer"),
        "setting" => format!("A {title} setting"),
        "setting-page" => format!("A {title} settings page"),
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
