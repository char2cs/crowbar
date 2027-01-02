use crate::schema::Control;
use crate::schema::ControlWidth;
use crate::schema::Need;
use crate::schema::Page;
use crate::schema::Row;
use crate::schema::Section;
use crate::schema::catalog::number_setting::NumberSetting;
use crate::schema::catalog::rows::row;
use crate::values::Value;

const INDENT_SIZE: NumberSetting = NumberSetting::normalized((8.0, 32.0, 1.0), 16.0);

pub(in crate::schema::catalog::client) fn page() -> Page {
    Page::new("file-explorer", "Files", "tree-structure")
        .indexed(crate::schema::catalog::search_index::entries(
            crate::schema::catalog::search_index::FILES,
        ))
        .block(display())
        .block(filters())
}

fn display() -> Section {
    Section::new("Display")
        .headerless()
        .row(row(
            ("fileTreeIndentSize", "Indent Size"),
            "Pixels per nesting level",
            INDENT_SIZE.plain(ControlWidth::NumberCompact),
            INDENT_SIZE.default,
        ))
        .row(density())
        .row(row(
            ("compactFoldersInFileTree", "Compact Folders"),
            "Collapse single-child folder chains",
            Control::switch(),
            Value::Bool(false),
        ))
        .row(row(
            ("showHiddenFilesInFileTree", "Show Hidden Files"),
            "Show dotfiles and hidden directories",
            Control::switch(),
            Value::Bool(true),
        ))
        .row(row(
            ("showGitignoredFilesInFileTree", "Hide ignored files"),
            "Hide files an extension marks as ignored",
            Control::inverted_switch(),
            Value::Bool(true),
        ))
}

fn density() -> Row {
    row(
        ("fileTreeDensity", "Density"),
        "Choose file tree row spacing",
        Control::select(
            &[
                ("compact", "Compact"),
                ("default", "Default"),
                ("comfortable", "Comfortable"),
            ],
            ControlWidth::Default,
        ),
        "default",
    )
    .needing(Need::DenseRows)
}

fn filters() -> Section {
    Section::new("Filters")
        .row(patterns(
            "hiddenFilePatterns",
            "Hidden Files",
            "*.log, *.tmp, **/*.bak",
        ))
        .row(patterns(
            "hiddenDirectoryPatterns",
            "Hidden Directories",
            "node_modules, .git, build/",
        ))
}

fn patterns(
    key: &str,
    label: &str,
    placeholder: &str,
) -> Row {
    row(
        (key, label),
        "Comma-separated glob patterns",
        Control::text_list(placeholder, ControlWidth::Text),
        Value::List(Vec::new()),
    )
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn gitignore_is_inverted_and_filters_default_to_empty_lists() {
        let page = page();
        let gitignore = page
            .rows()
            .find(|row| row.key().as_str() == "showGitignoredFilesInFileTree");
        assert!(matches!(
            gitignore.map(|row| &row.control),
            Some(Control::Switch { invert: true })
        ));
        let filters: Vec<&Row> = page
            .rows()
            .filter(|row| row.key().as_str().starts_with("hidden"))
            .collect();
        assert_eq!(filters.len(), 2);
        assert!(
            filters
                .iter()
                .all(|row| row.default == Some(Value::List(Vec::new())))
        );
    }
}
